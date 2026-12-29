package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput       = errors.New("auth: 用户名或密码不合法")
	ErrUsernameTaken      = errors.New("auth: 用户名已被使用")
	ErrInvalidCredentials = errors.New("auth: 用户名或密码错误")
	ErrInvalidToken       = errors.New("auth: 无效的token")
)

type AuthService struct {
	users  *repository.UserRepository
	secret []byte
	ttl    time.Duration
}

type LoginResult struct {
	Token string      `json:"token"`
	User  *model.User `json:"user"`
}

func NewAuthService(users *repository.UserRepository, secret string, ttl time.Duration) *AuthService {
	return &AuthService{
		users:  users,
		secret: []byte(secret),
		ttl:    ttl,
	}
}

// Register 注册新用户
// 密码只存 bcrypt 哈希，绝不能存明文
func (s *AuthService) Register(ctx context.Context, username string, password string) (*model.User, error) {
	username, err := normalizeUsername(username)
	if err != nil {
		return nil, err
	}

	if err := validatePassword(password); err != nil {
		return nil, err
	}

	// 校验用户名是否已被使用
	// 并发下可能有竞态，所以数据库 username 必须加唯一索引
	_, err = s.users.GetByUsername(ctx, username)
	if err == nil {
		return nil, ErrUsernameTaken
	}

	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("查询用户名: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("生成密码哈希: %w", err)
	}

	id, err := s.users.Create(ctx, username, string(hash), "user")
	if err != nil { // 这里这么些是不是不太好？
		// 并发下唯一索引冲突，由 repository 翻译这个错误
		if errors.Is(err, repository.ErrDuplicateUsername) {
			return nil, ErrUsernameTaken
		}
		return nil, fmt.Errorf("创建用户: %w", err)
	}

	// 返回给调用方的对象不带密码哈希
	result := model.User{
		ID:       id,
		Username: username,
		Role:     "user",
	}

	return &result, nil
}

// Login 验证账号密码，成功时返回 JWT
func (s *AuthService) Login(ctx context.Context, username string, password string) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		// 用户不存在和密码错误返回同一个错误
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("查询用户: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.issueToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

func normalizeUsername(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 3 || n > 32 {
		return "", ErrInvalidInput
	}
	if strings.ContainsFunc(s, unicode.IsSpace) {
		return "", ErrInvalidInput
	}
	return s, nil
}

func validatePassword(p string) error {
	if len(p) < 8 || len(p) > 72 {
		return ErrInvalidInput
	}
	return nil
}

// issueToken 签发 JWT。用户 ID 放进标准字段 Subject
func (s *AuthService) issueToken(userID int64) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("签发 token: %w", err)
	}

	return tokenString, nil
}

// ParseToken 验证签名和过期时间，返回用户 ID
func (s *AuthService) ParseToken(tokenString string) (int64, error) {
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return 0, ErrInvalidToken
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(t *jwt.Token) (any, error) {
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, ErrInvalidToken
	}
	return userID, nil
}

func (s *AuthService) GetUser(ctx context.Context, userID int64) (*model.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}
