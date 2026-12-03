package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/1440603524/forma-api/model"
)

const (
	authTokenTTL = 30 * 24 * time.Hour
	jwtHeader    = `{"alg":"HS256","typ":"JWT"}`
)

var ErrInvalidCredentials = errors.New("账号或密码错误")

type AuthUser struct {
	ID          int64  `json:"id"`          // 主键 ID
	Username    string `json:"username"`    // 登录账号
	DisplayName string `json:"displayName"` // 显示名称
}

type AuthSession struct {
	Token string   `json:"token"` // 访问令牌
	User  AuthUser `json:"user"`  // 当前用户
}

type authClaims struct {
	Sub  int64  `json:"sub"`
	Usr  string `json:"usr"`
	Name string `json:"name"`
	Exp  int64  `json:"exp"`
}

func (s *AuthService) Login(ctx context.Context, username, password string) (AuthSession, error) {
	if len(s.secret) == 0 {
		return AuthSession{}, errors.New("AUTH_SECRET 未配置")
	}

	var user model.User
	err := s.database.WithContext(ctx).
		Where("LOWER(username) = LOWER(?) AND password_hash = extensions.crypt(?, password_hash)", username, password).
		Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return AuthSession{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthSession{}, err
	}

	authUser := AuthUser{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
	}

	token, err := s.signToken(authUser)
	if err != nil {
		return AuthSession{}, err
	}

	return AuthSession{
		Token: token,
		User:  authUser,
	}, nil
}

func (s *AuthService) GetUser(ctx context.Context, userID int64) (AuthUser, error) {
	var user model.User
	err := s.database.WithContext(ctx).Take(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return AuthUser{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthUser{}, err
	}

	return AuthUser{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
	}, nil
}

func (s *AuthService) VerifyToken(token string) (AuthUser, error) {
	if len(s.secret) == 0 {
		return AuthUser{}, errors.New("AUTH_SECRET 未配置")
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != base64.RawURLEncoding.EncodeToString([]byte(jwtHeader)) {
		return AuthUser{}, ErrInvalidCredentials
	}

	signingInput := parts[0] + "." + parts[1]
	expectedSig := s.sign(signingInput)
	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(actualSig, expectedSig) {
		return AuthUser{}, ErrInvalidCredentials
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return AuthUser{}, ErrInvalidCredentials
	}

	var claims authClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return AuthUser{}, ErrInvalidCredentials
	}

	if claims.Sub <= 0 || claims.Exp <= time.Now().Unix() {
		return AuthUser{}, ErrInvalidCredentials
	}

	return AuthUser{
		ID:          claims.Sub,
		Username:    claims.Usr,
		DisplayName: claims.Name,
	}, nil
}

func (s *AuthService) signToken(user AuthUser) (string, error) {
	claims := authClaims{
		Sub:  user.ID,
		Usr:  user.Username,
		Name: user.DisplayName,
		Exp:  time.Now().Add(authTokenTTL).Unix(),
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	headerEnc := base64.RawURLEncoding.EncodeToString([]byte(jwtHeader))
	payloadEnc := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := headerEnc + "." + payloadEnc
	signatureEnc := base64.RawURLEncoding.EncodeToString(s.sign(signingInput))
	return signingInput + "." + signatureEnc, nil
}

func (s *AuthService) sign(input string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(input))
	return mac.Sum(nil)
}
