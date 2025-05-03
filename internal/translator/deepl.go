package translator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	// DeepLAPIEndpoint is the endpoint for DeepL API v2
	DeepLAPIEndpoint = "https://api-free.deepl.com/v2/translate"

	// ChunkSize defines how many texts will be sent in a single request
	ChunkSize = 50

	// MaxRequestsPer500ms limits the number of requests per 500ms
	MaxRequestsPer500ms = 20
)

// Options represents configuration options for the translator
type Options struct {
	// APIKey is your DeepL API key
	APIKey string

	// HttpClient allows for a custom HTTP client
	HttpClient *http.Client

	// Languages is a list of supported target languages
	Languages []string
}

// Translator handles translation requests to DeepL
type Translator struct {
	apiKey     string
	httpClient *http.Client
	languages  []string

	// Rate limiter data
	requestsMutex sync.Mutex
	requestTimes  []time.Time
}

// TranslationRequest represents a request to DeepL API
type TranslationRequest struct {
	Text       []string `json:"text"`
	TargetLang string   `json:"target_lang"`
	SourceLang string   `json:"source_lang,omitempty"`
}

// TranslationResponse represents a response from DeepL API
type TranslationResponse struct {
	Translations []Translation `json:"translations"`
}

// Translation represents a single translated text
type Translation struct {
	Text       string `json:"text"`
	SourceLang string `json:"detected_source_language"`
}

// TranslationResult represents the result of a translation operation
type TranslationResult struct {
	Text       string
	SourceLang string
	TargetLang string
	Error      error
}

// MultiTranslationResult holds results for batch translations
type MultiTranslationResult struct {
	Results    []TranslationResult
	TargetLang string
}

// New creates a new Translator instance
func New(options Options) (*Translator, error) {
	if options.APIKey == "" {
		return nil, errors.New("APIKey is required")
	}

	if len(options.Languages) == 0 {
		return nil, errors.New("at least one language must be specified")
	}

	httpClient := options.HttpClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	return &Translator{
		apiKey:       options.APIKey,
		httpClient:   httpClient,
		languages:    options.Languages,
		requestTimes: make([]time.Time, 0, MaxRequestsPer500ms),
	}, nil
}

// Translate translates a single text to the target language
func (t *Translator) Translate(ctx context.Context, text, targetLang string) (TranslationResult, error) {
	results, err := t.TranslateTexts(ctx, []string{text}, targetLang)
	if err != nil {
		return TranslationResult{Error: err}, err
	}

	if len(results.Results) == 0 {
		return TranslationResult{Error: errors.New("empty translation result")}, nil
	}

	return results.Results[0], nil
}

// TranslateTexts translates multiple texts to the target language
func (t *Translator) TranslateTexts(ctx context.Context, texts []string, targetLang string) (MultiTranslationResult, error) {
	result := MultiTranslationResult{
		Results:    make([]TranslationResult, 0, len(texts)),
		TargetLang: targetLang,
	}

	// Split texts into chunks of ChunkSize
	for i := 0; i < len(texts); i += ChunkSize {
		end := i + ChunkSize
		if end > len(texts) {
			end = len(texts)
		}

		chunk := texts[i:end]
		chunkResults, err := t.translateChunk(ctx, chunk, targetLang)
		if err != nil {
			return result, err
		}

		result.Results = append(result.Results, chunkResults...)
	}

	return result, nil
}

// TranslateToAllLanguages translates a single text to all configured languages
func (t *Translator) TranslateToAllLanguages(ctx context.Context, text string) (map[string]TranslationResult, error) {
	return t.translateTextsToAllLanguages(ctx, []string{text})
}

// TranslateTextsToAllLanguages translates multiple texts to all configured languages
func (t *Translator) TranslateTextsToAllLanguages(ctx context.Context, texts []string) (map[string]MultiTranslationResult, error) {
	results := make(map[string]MultiTranslationResult)

	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error
	var errMu sync.Mutex

	for _, lang := range t.languages {
		wg.Add(1)
		go func(targetLang string) {
			defer wg.Done()

			result, err := t.TranslateTexts(ctx, texts, targetLang)
			if err != nil {
				errMu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("translation to %s failed: %w", targetLang, err)
				}
				errMu.Unlock()
				return
			}

			mu.Lock()
			results[targetLang] = result
			mu.Unlock()
		}(lang)
	}

	wg.Wait()

	if firstErr != nil {
		return results, firstErr
	}

	return results, nil
}

// translateTextsToAllLanguages is a helper function that handles both single and multiple texts
func (t *Translator) translateTextsToAllLanguages(ctx context.Context, texts []string) (map[string]TranslationResult, error) {
	multiResults, err := t.TranslateTextsToAllLanguages(ctx, texts)
	if err != nil {
		return nil, err
	}

	// If we're only dealing with a single text, extract the first result from each language
	if len(texts) == 1 {
		results := make(map[string]TranslationResult)
		for lang, multiResult := range multiResults {
			if len(multiResult.Results) > 0 {
				results[lang] = multiResult.Results[0]
			}
		}
		return results, nil
	}

	return nil, errors.New("multiple texts provided to single text translator")
}

// translateChunk handles the translation of a chunk of texts
func (t *Translator) translateChunk(ctx context.Context, texts []string, targetLang string) ([]TranslationResult, error) {
	// Check if we need to wait due to rate limiting
	if err := t.checkRateLimit(); err != nil {
		return nil, err
	}

	req := TranslationRequest{
		Text:       texts,
		TargetLang: targetLang,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, DeepLAPIEndpoint, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "DeepL-Auth-Key "+t.apiKey)

	// Record this request for rate limiting
	t.recordRequest()

	resp, err := t.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error sending request to DeepL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("DeepL API error (status %d): %s", resp.StatusCode, string(body))
	}

	var apiResp TranslationResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	results := make([]TranslationResult, len(apiResp.Translations))
	for i, translation := range apiResp.Translations {
		results[i] = TranslationResult{
			Text:       translation.Text,
			SourceLang: translation.SourceLang,
			TargetLang: targetLang,
		}
	}

	return results, nil
}

// checkRateLimit checks if we need to wait due to rate limiting
func (t *Translator) checkRateLimit() error {
	t.requestsMutex.Lock()
	defer t.requestsMutex.Unlock()

	now := time.Now()

	// Remove requests older than 500ms
	cutoff := now.Add(-500 * time.Millisecond)
	newRequestTimes := make([]time.Time, 0, MaxRequestsPer500ms)

	for _, requestTime := range t.requestTimes {
		if requestTime.After(cutoff) {
			newRequestTimes = append(newRequestTimes, requestTime)
		}
	}

	t.requestTimes = newRequestTimes

	// Check if we've reached the limit
	if len(t.requestTimes) >= MaxRequestsPer500ms {
		oldestAllowed := t.requestTimes[0]
		waitTime := 500*time.Millisecond - now.Sub(oldestAllowed)
		if waitTime > 0 {
			t.requestsMutex.Unlock() // Unlock while sleeping
			time.Sleep(waitTime)
			t.requestsMutex.Lock() // Lock again
		}
	}

	return nil
}

// recordRequest adds the current time to the request times list
func (t *Translator) recordRequest() {
	t.requestsMutex.Lock()
	defer t.requestsMutex.Unlock()

	t.requestTimes = append(t.requestTimes, time.Now())
}
