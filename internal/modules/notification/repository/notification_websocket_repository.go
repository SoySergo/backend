package notificationRepository

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type centrifugoRepo struct {
	logger   *zap.Logger
	apiKey   string
	endpoint string
	client   *http.Client
}

type NotificationRepository interface {
	GetActiveChannels(pattern string) ([]string, error)
	Broadcast(channels []string, data interface{}) error
}

func NewCentrifugoRepo(logger *zap.Logger, apiKey, endpoint string) NotificationRepository {
	return &centrifugoRepo{
		logger:   logger,
		apiKey:   apiKey,
		endpoint: endpoint,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

// Structs
type APIRequest struct {
	Method string      `json:"method"`
	Params interface{} `json:"params"`
}

type presenceChannelsResponse struct {
	Result struct {
		Channels map[string]interface{} `json:"channels"`
	} `json:"result"`
}

// GetActiveChannels returns channels matching a pattern.
func (c *centrifugoRepo) GetActiveChannels(pattern string) ([]string, error) {
	req := APIRequest{
		Method: "channels",
		Params: map[string]interface{}{
			"pattern": pattern,
		},
	}

	body, _ := json.Marshal(req)
	resp, err := c.doAPIRequest(body)
	if err != nil {
		return nil, err
	}

	var result presenceChannelsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		c.logger.Error("Error unmarshal response", zap.Error(err))
		return nil, err
	}

	var active []string
	for ch := range result.Result.Channels {
		active = append(active, ch)
	}

	return active, nil
}

// Broadcast sends a message to multiple channels in safe-size chunks.
func (c *centrifugoRepo) Broadcast(channels []string, data interface{}) error {
	if len(channels) == 0 {
		return nil
	}

	const maxChannelsPerBroadcast = 100
	for i := 0; i < len(channels); i += maxChannelsPerBroadcast {
		end := i + maxChannelsPerBroadcast
		if end > len(channels) {
			end = len(channels)
		}

		chunk := channels[i:end]
		req := APIRequest{
			Method: "broadcast",
			Params: map[string]interface{}{
				"channels":     chunk,
				"data":         data,
				"skip_history": true,
			},
		}
		c.logger.Debug("send broadcast")
		body, _ := json.Marshal(req)
		_, err := c.doAPIRequest(body)
		if err != nil {
			c.logger.Error("Error request broadcast", zap.Error(err))
			return err
		}
	}

	return nil
}

func (c *centrifugoRepo) doAPIRequest(body []byte) ([]byte, error) {
	req, err := http.NewRequest("POST", c.endpoint+"/api", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "apikey "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(resp.Body)
	return buf.Bytes(), err
}
