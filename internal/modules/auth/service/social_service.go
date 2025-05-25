package authService

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	"go.uber.org/zap"
)

type socialService struct {
	httpClient *http.Client
	logger     *zap.Logger
}

func NewSocialService(logger *zap.Logger) authDomain.SocialService {
	return &socialService{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

func (s *socialService) GetGoogleUserInfo(accessToken string) (*authDomain.GoogleUserInfo, error) {
	url := fmt.Sprintf("https://www.googleapis.com/oauth2/v2/userinfo?access_token=%s", accessToken)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		s.logger.Error("Failed to get Google user info",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to get user info from Google")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.logger.Error("Google API returned non-200 status",
			zap.Int("status_code", resp.StatusCode),
		)
		return nil, errors.NewExternalError(nil, "Failed to get user info from Google")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("Failed to read Google response body",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to read Google response")
	}

	var userInfo authDomain.GoogleUserInfo
	err = json.Unmarshal(body, &userInfo)
	if err != nil {
		s.logger.Error("Failed to unmarshal Google user info",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to parse Google response")
	}

	return &userInfo, nil
}

func (s *socialService) GetFacebookUserInfo(accessToken string) (*authDomain.FacebookUserInfo, error) {
	url := fmt.Sprintf("https://graph.facebook.com/me?fields=id,email,name,first_name,last_name,picture&access_token=%s", accessToken)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		s.logger.Error("Failed to get Facebook user info",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to get user info from Facebook")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.logger.Error("Facebook API returned non-200 status",
			zap.Int("status_code", resp.StatusCode),
		)
		return nil, errors.NewExternalError(nil, "Failed to get user info from Facebook")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("Failed to read Facebook response body",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to read Facebook response")
	}

	var userInfo authDomain.FacebookUserInfo
	err = json.Unmarshal(body, &userInfo)
	if err != nil {
		s.logger.Error("Failed to unmarshal Facebook user info",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to parse Facebook response")
	}

	return &userInfo, nil
}
