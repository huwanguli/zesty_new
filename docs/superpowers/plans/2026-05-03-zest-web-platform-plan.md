# Zest Web Platform — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans or superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a web-based API test management platform with Vue 3 frontend, Go Gin backend, and Zest CLI as MQ-driven executor, communicating via RabbitMQ.

**Architecture:** Three independent components — Vue 3 SPA (polling API for results), Go Gin API Server (CRUD + job dispatch + result consumption), Zest serve mode (MQ consumer → runner → MQ publisher). All communicate exclusively through REST API (frontend ↔ backend) and RabbitMQ (backend ↔ Zest).

**Tech Stack:** Vue 3 + Pinia + Element Plus | Go 1.26 + Gin + GORM + slog | MySQL 8.0 | RabbitMQ 3.x

---

## Phase 1: Auth + Environment + Case CRUD

### Task 1: Server project scaffold

**Files:**
- Create: `server/go.mod`
- Create: `server/config/config.go`
- Create: `server/cmd/server/main.go` (minimal)

- [ ] **Step 1: Initialize Go module**

```bash
cd D:\CodeProgram\opencode\zesty\server && go mod init zest-server
```

- [ ] **Step 2: Create config structure**

```go
// server/config/config.go
package config

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	RabbitMQ RabbitMQConfig
	JWT      JWTConfig
}

type ServerConfig struct {
	Port string
	Mode string // debug / release
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Charset  string
}

func (d DatabaseConfig) DSN() string {
	return d.User + ":" + d.Password + "@tcp(" + d.Host + ":" + d.Port + ")/" + d.DBName + "?charset=" + d.Charset + "&parseTime=True&loc=Local"
}

type RabbitMQConfig struct {
	URL         string
	Exchange    string
	ResultQueue string
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{Port: "8080", Mode: "debug"},
		Database: DatabaseConfig{
			Host: "localhost", Port: "3306", User: "root",
			Password: "root", DBName: "zest_platform", Charset: "utf8mb4",
		},
		RabbitMQ: RabbitMQConfig{
			URL: "amqp://guest:guest@localhost:5672",
			Exchange: "test_jobs", ResultQueue: "test_results",
		},
		JWT: JWTConfig{Secret: "change-me-in-production", ExpireHours: 24},
	}
}
```

- [ ] **Step 3: Create minimal main.go**

```go
// server/cmd/server/main.go
package main

import (
	"fmt"
	"zest-server/config"
)

func main() {
	cfg := config.Load()
	fmt.Printf("starting server on :%s (mode: %s)\n", cfg.Server.Port, cfg.Server.Mode)
}
```

- [ ] **Step 4: Verify it compiles**

```bash
cd D:\CodeProgram\opencode\zesty\server && go run ./cmd/server
# Expected: "starting server on :8080 (mode: debug)"
```

---

### Task 2: Customized slog logger

**Files:**
- Create: `server/logger/logger.go`

Package provides structured logging with source file location and request_id from context.

- [ ] **Step 1: Create logger package**

```go
// server/logger/logger.go
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type contextKey string

const requestIDKey contextKey = "request_id"

var log *slog.Logger

func Init(mode string) {
	var handler slog.Handler
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}

	if mode == "release" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = newTextHandler(os.Stdout, opts)
	}

	log = slog.New(handler)
	slog.SetDefault(log)
}

func Info(ctx context.Context, msg string, args ...any) {
	slog.Default().Log(ctx, slog.LevelInfo, msg, append([]any{source()}, args...)...)
}

func Error(ctx context.Context, msg string, args ...any) {
	slog.Default().Log(ctx, slog.LevelError, msg, append([]any{source()}, args...)...)
}

func Warn(ctx context.Context, msg string, args ...any) {
	slog.Default().Log(ctx, slog.LevelWarn, msg, append([]any{source()}, args...)...)
}

func Debug(ctx context.Context, msg string, args ...any) {
	slog.Default().Log(ctx, slog.LevelDebug, msg, append([]any{source()}, args...)...)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func GetRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

func source() slog.Attr {
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		return slog.Attr{}
	}
	file = trimPath(file)
	return slog.String("source", file+":"+itoa(line))
}

func trimPath(path string) string {
	if idx := strings.LastIndex(path, "zesty"); idx != -1 {
		return path[idx:]
	}
	return filepath.Base(path)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// textHandler implements slog.Handler for colored text output
type textHandler struct {
	opts slog.HandlerOptions
	w    io.Writer
}

func newTextHandler(w io.Writer, opts *slog.HandlerOptions) *textHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	return &textHandler{w: w, opts: *opts}
}

func (h *textHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

func (h *textHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(levelColor(r.Level))
	b.WriteString(r.Message)
	b.WriteString("\033[0m ")

	r.Attrs(func(a slog.Attr) bool {
		b.WriteString("\033[90m")
		b.WriteString(a.Key)
		b.WriteString("\033[0m=\033[36m")
		b.WriteString(a.Value.String())
		b.WriteString("\033[0m ")
		return true
	})

	b.WriteString("\n")
	_, err := h.w.Write([]byte(b.String()))
	return err
}

func (h *textHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *textHandler) WithGroup(name string) slog.Handler {
	return h
}

func levelColor(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return "\033[31mERROR \033[0m"
	case level >= slog.LevelWarn:
		return "\033[33mWARN  \033[0m"
	case level >= slog.LevelInfo:
		return "\033[32mINFO  \033[0m"
	default:
		return "\033[37mDEBUG \033[0m"
	}
}
```

- [ ] **Step 2: Verify logger compiles**

```bash
cd D:\CodeProgram\opencode\zesty\server && go build ./logger
```

---

### Task 3: Database models + GORM init

**Files:**
- Create: `server/model/user.go`
- Create: `server/model/environment.go`
- Create: `server/model/test_case.go`
- Create: `server/database/database.go`

- [ ] **Step 1: Install GORM and MySQL driver**

```bash
cd D:\CodeProgram\opencode\zesty\server && go get gorm.io/gorm gorm.io/driver/mysql
```

- [ ] **Step 2: Create user model**

```go
// server/model/user.go
package model

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Role         string    `gorm:"size:16;default:user" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
```

- [ ] **Step 3: Create environment model**

```go
// server/model/environment.go
package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) { return json.Marshal(j) }
func (j *JSONMap) Scan(v interface{}) error    { return json.Unmarshal(v.([]byte), j) }

type Environment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	BaseURL   string    `gorm:"size:512;not null" json:"base_url"`
	Variables JSONMap   `gorm:"type:json" json:"variables"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

- [ ] **Step 4: Create test_case model**

```go
// server/model/test_case.go
package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type JSONArray []interface{}

func (j JSONArray) Value() (driver.Value, error) { return json.Marshal(j) }
func (j *JSONArray) Scan(v interface{}) error    { return json.Unmarshal(v.([]byte), j) }

type JSONStringArray []string

func (j JSONStringArray) Value() (driver.Value, error) { return json.Marshal(j) }
func (j *JSONStringArray) Scan(v interface{}) error    { return json.Unmarshal(v.([]byte), j) }

type TestCase struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	CaseKey       string          `gorm:"size:128;uniqueIndex;not null" json:"case_key"`
	Name          string          `gorm:"size:255;not null" json:"name"`
	Description   string          `gorm:"type:text" json:"description"`
	Protocol      string          `gorm:"size:16;default:http" json:"protocol"`
	Method        string          `gorm:"size:16;not null" json:"method"`
	Path          string          `gorm:"size:512;not null" json:"path"`
	Headers       JSONMap         `gorm:"type:json" json:"headers"`
	Body          JSONMap         `gorm:"type:json" json:"body"`
	BodyType      string          `gorm:"size:16;default:json" json:"body_type"`
	Variables     JSONMap         `gorm:"type:json" json:"variables"`
	ValidateRules JSONArray        `gorm:"type:json;not null" json:"validate_rules"`
	ExtractRules  JSONMap         `gorm:"type:json" json:"extract_rules"`
	Needs         JSONStringArray `gorm:"type:json" json:"needs"`
	UserID        uint            `gorm:"not null;index" json:"user_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}
```

- [ ] **Step 5: Create database init package**

```go
// server/database/database.go
package database

import (
	"zest-server/config"
	"zest-server/logger"
	"zest-server/model"

	"context"
	"log/slog"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init(cfg *config.DatabaseConfig) {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: &gormLogger{},
	})
	if err != nil {
		slog.Error("db connect failed", "err", err)
		panic(err)
	}
	DB.AutoMigrate(&model.User{}, &model.Environment{}, &model.TestCase{})
	logger.Info(context.Background(), "database initialized")
}

type gormLogger struct{}

func (l *gormLogger) Printf(format string, args ...interface{}) {
	slog.Debug("gorm", "sql", slog.String("sql", format))
}
```

- [ ] **Step 6: Verify models compile**

```bash
cd D:\CodeProgram\opencode\zesty\server && go build ./model ./database
```

---

### Task 4: Utility — unified response

**Files:**
- Create: `server/util/response.go`
- Create: `server/util/errors.go`

- [ ] **Step 1: Create response helper**

```go
// server/util/response.go
package util

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type R struct {
	Code int         `json:"code"`
	Data interface{} `json:"data,omitempty"`
	Msg  string      `json:"msg"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, R{Code: 0, Data: data, Msg: "success"})
}

func Error(c *gin.Context, httpCode, bizCode int, msg string) {
	c.JSON(httpCode, R{Code: bizCode, Msg: msg})
}

func BadRequest(c *gin.Context, msg string) {
	Error(c, http.StatusBadRequest, ErrParam, msg)
}

func Unauthorized(c *gin.Context, msg string) {
	Error(c, http.StatusUnauthorized, ErrUnauthorized, msg)
}

func NotFound(c *gin.Context, msg string) {
	Error(c, http.StatusNotFound, ErrNotFound, msg)
}

func InternalError(c *gin.Context, msg string) {
	Error(c, http.StatusInternalServerError, ErrInternal, msg)
}
```

- [ ] **Step 2: Create error codes**

```go
// server/util/errors.go
package util

const (
	ErrParam        = 1001
	ErrUnauthorized = 1002
	ErrNotFound     = 1003
	ErrBusiness     = 2001
	ErrInternal     = 5000
)
```

- [ ] **Step 3: Install Gin**

```bash
cd D:\CodeProgram\opencode\zesty\server && go get github.com/gin-gonic/gin
```

- [ ] **Step 4: Verify util compiles**

```bash
cd D:\CodeProgram\opencode\zesty\server && go build ./util
```

---

### Task 5: Middleware (JWT + CORS + Request Logger)

**Files:**
- Create: `server/middleware/auth.go`
- Create: `server/middleware/cors.go`
- Create: `server/middleware/logger.go`

- [ ] **Step 1: Install JWT dependency**

```bash
cd D:\CodeProgram\opencode\zesty\server && go get github.com/golang-jwt/jwt/v5 golang.org/x/crypto
```

- [ ] **Step 2: Create JWT auth middleware**

```go
// server/middleware/auth.go
package middleware

import (
	"zest-server/config"
	"zest-server/util"

	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret []byte

func InitJWT(cfg *config.JWTConfig) {
	jwtSecret = []byte(cfg.Secret)
}

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			util.Unauthorized(c, "missing token")
			c.Abort()
			return
		}
		tokenStr := auth[7:]
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			util.Unauthorized(c, "invalid token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func GenerateToken(userID uint, username, role string, cfg *config.JWTConfig) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}
```

- [ ] **Step 3: Create CORS middleware**

```go
// server/middleware/cors.go
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 4: Create request logger middleware**

```go
// server/middleware/logger.go
package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start).String(),
		)
	}
}
```

---

### Task 6: User auth (register + login)

**Files:**
- Create: `server/dto/auth.go`
- Create: `server/repository/user_repo.go`
- Create: `server/service/auth_service.go`
- Create: `server/handler/auth_handler.go`

- [ ] **Step 1: Create auth DTOs**

```go
// server/dto/auth.go
package dto

type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResp struct {
	Token    string `json:"token"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}
```

- [ ] **Step 2: Create user repository**

```go
// server/repository/user_repo.go
package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(u *model.User) error { return r.db.Create(u).Error }
func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.db.Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}
```

- [ ] **Step 3: Create auth service**

```go
// server/service/auth_service.go
package service

import (
	"zest-server/config"
	"zest-server/dto"
	"zest-server/middleware"
	"zest-server/model"
	"zest-server/repository"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepo
	cfg      *config.JWTConfig
}

func NewAuthService(userRepo *repository.UserRepo, cfg *config.JWTConfig) *AuthService {
	return &AuthService{userRepo: userRepo, cfg: cfg}
}

func (s *AuthService) Register(req *dto.RegisterReq) (*dto.AuthResp, error) {
	_, err := s.userRepo.FindByUsername(req.Username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &model.User{Username: req.Username, PasswordHash: string(hash), Role: "user"}
	if err := s.userRepo.Create(u); err != nil {
		return nil, err
	}

	token, err := middleware.GenerateToken(u.ID, u.Username, u.Role, s.cfg)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResp{Token: token, UserID: u.ID, Username: u.Username, Role: u.Role}, nil
}

func (s *AuthService) Login(req *dto.LoginReq) (*dto.AuthResp, error) {
	u, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}
	token, err := middleware.GenerateToken(u.ID, u.Username, u.Role, s.cfg)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResp{Token: token, UserID: u.ID, Username: u.Username, Role: u.Role}, nil
}
```

- [ ] **Step 4: Create auth handler**

```go
// server/handler/auth_handler.go
package handler

import (
	"zest-server/dto"
	"zest-server/service"
	"zest-server/util"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	resp, err := h.svc.Register(&req)
	if err != nil {
		util.Error(c, 400, util.ErrBusiness, err.Error())
		return
	}
	util.Success(c, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	resp, err := h.svc.Login(&req)
	if err != nil {
		util.Error(c, 400, util.ErrBusiness, err.Error())
		return
	}
	util.Success(c, resp)
}
```

---

### Task 7: Router + main.go wiring

**Files:**
- Create: `server/router/router.go`
- Modify: `server/cmd/server/main.go`

- [ ] **Step 1: Create router**

```go
// server/router/router.go
package router

import (
	"zest-server/config"
	"zest-server/database"
	"zest-server/handler"
	"zest-server/middleware"
	"zest-server/repository"
	"zest-server/service"

	"github.com/gin-gonic/gin"
)

func Setup(cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	middleware.InitJWT(&cfg.JWT)

	r := gin.New()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS())
	r.Use(gin.Recovery())

	db := database.DB
	userRepo := repository.NewUserRepo(db)
	authSvc := service.NewAuthService(userRepo, &cfg.JWT)
	authH := handler.NewAuthHandler(authSvc)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}
	}

	return r
}
```

- [ ] **Step 2: Update main.go**

```go
// server/cmd/server/main.go
package main

import (
	"zest-server/config"
	"zest-server/database"
	"zest-server/logger"
	"zest-server/router"

	"context"
	"log/slog"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.Server.Mode)

	logger.Info(context.Background(), "starting server", "port", cfg.Server.Port, "mode", cfg.Server.Mode)
	database.Init(&cfg.Database)

	r := router.Setup(cfg)
	slog.Info("server listening", "port", cfg.Server.Port)
	r.Run(":" + cfg.Server.Port)
}
```

- [ ] **Step 3: Verify server starts**

```bash
cd D:\CodeProgram\opencode\zesty\server && go run ./cmd/server
# Expected: starts up (will fail if MySQL not running, that's ok for now)
```

---

### Task 8: Environment CRUD

**Files:**
- Create: `server/dto/environment.go`
- Create: `server/repository/environment_repo.go`
- Create: `server/service/environment_service.go`
- Create: `server/handler/environment_handler.go`
- Modify: `server/router/router.go`

- [ ] **Step 1: Create environment DTOs**

```go
// server/dto/environment.go
package dto

import "zest-server/model"

type CreateEnvReq struct {
	Name      string         `json:"name" binding:"required"`
	BaseURL   string         `json:"base_url" binding:"required"`
	Variables model.JSONMap  `json:"variables"`
}

type UpdateEnvReq struct {
	Name      string         `json:"name"`
	BaseURL   string         `json:"base_url"`
	Variables model.JSONMap  `json:"variables"`
}
```

- [ ] **Step 2: Create environment repository**

```go
// server/repository/environment_repo.go
package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
)

type EnvironmentRepo struct {
	db *gorm.DB
}

func NewEnvironmentRepo(db *gorm.DB) *EnvironmentRepo {
	return &EnvironmentRepo{db: db}
}

func (r *EnvironmentRepo) List(userID uint) ([]model.Environment, error) {
	var envs []model.Environment
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&envs).Error
	return envs, err
}

func (r *EnvironmentRepo) FindByID(id uint) (*model.Environment, error) {
	var env model.Environment
	err := r.db.First(&env, id).Error
	if err != nil {
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepo) Create(env *model.Environment) error {
	return r.db.Create(env).Error
}

func (r *EnvironmentRepo) Update(env *model.Environment) error {
	return r.db.Save(env).Error
}

func (r *EnvironmentRepo) Delete(id uint) error {
	return r.db.Delete(&model.Environment{}, id).Error
}
```

- [ ] **Step 3: Create environment service**

```go
// server/service/environment_service.go
package service

import (
	"zest-server/dto"
	"zest-server/model"
	"zest-server/repository"
	"errors"
)

type EnvironmentService struct {
	repo *repository.EnvironmentRepo
}

func NewEnvironmentService(repo *repository.EnvironmentRepo) *EnvironmentService {
	return &EnvironmentService{repo: repo}
}

func (s *EnvironmentService) List(userID uint) ([]model.Environment, error) {
	return s.repo.List(userID)
}

func (s *EnvironmentService) Create(req *dto.CreateEnvReq, userID uint) (*model.Environment, error) {
	env := &model.Environment{
		Name: req.Name, BaseURL: req.BaseURL, Variables: req.Variables, UserID: userID,
	}
	if env.Variables == nil {
		env.Variables = model.JSONMap{}
	}
	return env, s.repo.Create(env)
}

func (s *EnvironmentService) Update(id, userID uint, req *dto.UpdateEnvReq) (*model.Environment, error) {
	env, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("environment not found")
	}
	if env.UserID != userID {
		return nil, errors.New("permission denied")
	}
	if req.Name != "" {
		env.Name = req.Name
	}
	if req.BaseURL != "" {
		env.BaseURL = req.BaseURL
	}
	if req.Variables != nil {
		env.Variables = req.Variables
	}
	return env, s.repo.Update(env)
}

func (s *EnvironmentService) Delete(id, userID uint) error {
	env, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("environment not found")
	}
	if env.UserID != userID {
		return errors.New("permission denied")
	}
	return s.repo.Delete(id)
}
```

- [ ] **Step 4: Create environment handler**

```go
// server/handler/environment_handler.go
package handler

import (
	"strconv"
	"zest-server/dto"
	"zest-server/service"
	"zest-server/util"

	"github.com/gin-gonic/gin"
)

type EnvironmentHandler struct {
	svc *service.EnvironmentService
}

func NewEnvironmentHandler(svc *service.EnvironmentService) *EnvironmentHandler {
	return &EnvironmentHandler{svc: svc}
}

func (h *EnvironmentHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	envs, err := h.svc.List(userID)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, envs)
}

func (h *EnvironmentHandler) Create(c *gin.Context) {
	var req dto.CreateEnvReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	env, err := h.svc.Create(&req, userID)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, env)
}

func (h *EnvironmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	var req dto.UpdateEnvReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	env, err := h.svc.Update(uint(id), userID, &req)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, env)
}

func (h *EnvironmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	userID := c.GetUint("user_id")
	if err := h.svc.Delete(uint(id), userID); err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, nil)
}
```

- [ ] **Step 5: Add environment routes to router**

In `server/router/router.go`, add after auth routes:
```go
envRepo := repository.NewEnvironmentRepo(db)
envSvc := service.NewEnvironmentService(envRepo)
envH := handler.NewEnvironmentHandler(envSvc)

envs := api.Group("/environments")
envs.Use(middleware.AuthRequired())
{
	envs.GET("", envH.List)
	envs.POST("", envH.Create)
	envs.PUT("/:id", envH.Update)
	envs.DELETE("/:id", envH.Delete)
}
```

---

### Task 9: Test Case CRUD

**Files:**
- Create: `server/dto/case.go`
- Create: `server/repository/case_repo.go`
- Create: `server/service/case_service.go`
- Create: `server/handler/case_handler.go`
- Modify: `server/router/router.go`

- [ ] **Step 1: Create case DTOs**

```go
// server/dto/case.go
package dto

import "zest-server/model"

type CreateCaseReq struct {
	CaseKey       string              `json:"case_key" binding:"required"`
	Name          string              `json:"name" binding:"required"`
	Description   string              `json:"description"`
	Protocol      string              `json:"protocol"`
	Method        string              `json:"method" binding:"required"`
	Path          string              `json:"path" binding:"required"`
	Headers       model.JSONMap       `json:"headers"`
	Body          model.JSONMap       `json:"body"`
	BodyType      string              `json:"body_type"`
	Variables     model.JSONMap       `json:"variables"`
	ValidateRules model.JSONArray     `json:"validate_rules" binding:"required"`
	ExtractRules  model.JSONMap       `json:"extract_rules"`
	Needs         model.JSONStringArray `json:"needs"`
}

type UpdateCaseReq struct {
	Name          *string              `json:"name"`
	Description   *string              `json:"description"`
	Protocol      *string              `json:"protocol"`
	Method        *string              `json:"method"`
	Path          *string              `json:"path"`
	Headers       *model.JSONMap       `json:"headers"`
	Body          *model.JSONMap       `json:"body"`
	BodyType      *string              `json:"body_type"`
	Variables     *model.JSONMap       `json:"variables"`
	ValidateRules *model.JSONArray     `json:"validate_rules"`
	ExtractRules  *model.JSONMap       `json:"extract_rules"`
	Needs         *model.JSONStringArray `json:"needs"`
}
```

- [ ] **Step 2: Create case repository**

```go
// server/repository/case_repo.go
package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
)

type CaseRepo struct {
	db *gorm.DB
}

func NewCaseRepo(db *gorm.DB) *CaseRepo { return &CaseRepo{db: db} }

func (r *CaseRepo) List(userID uint, offset, limit int) ([]model.TestCase, int64, error) {
	var cases []model.TestCase
	var total int64
	query := r.db.Model(&model.TestCase{}).Where("user_id = ?", userID)
	query.Count(&total)
	err := query.Order("created_at desc").Offset(offset).Limit(limit).Find(&cases).Error
	return cases, total, err
}

func (r *CaseRepo) FindByID(id uint) (*model.TestCase, error) {
	var tc model.TestCase
	err := r.db.First(&tc, id).Error
	return &tc, err
}

func (r *CaseRepo) Create(tc *model.TestCase) error { return r.db.Create(tc).Error }

func (r *CaseRepo) Update(tc *model.TestCase) error { return r.db.Save(tc).Error }

func (r *CaseRepo) Delete(id uint) error { return r.db.Delete(&model.TestCase{}, id).Error }
```

- [ ] **Step 3: Create case service**

```go
// server/service/case_service.go
package service

import (
	"zest-server/dto"
	"zest-server/model"
	"zest-server/repository"
	"errors"

	"gorm.io/gorm"
)

type CaseService struct {
	repo *repository.CaseRepo
}

func NewCaseService(repo *repository.CaseRepo) *CaseService {
	return &CaseService{repo: repo}
}

func (s *CaseService) List(userID uint, page, pageSize int) ([]model.TestCase, int64, error) {
	offset := (page - 1) * pageSize
	return s.repo.List(userID, offset, pageSize)
}

func (s *CaseService) Create(req *dto.CreateCaseReq, userID uint) (*model.TestCase, error) {
	_, total, _ := s.repo.List(userID, 0, 1)
	if total > 0 {
		return nil, errors.New("case_key already exists")
	}

	tc := s.fillCase(&model.TestCase{}, req, userID, true)
	return tc, s.repo.Create(tc)
}

func (s *CaseService) Update(id, userID uint, req *dto.UpdateCaseReq) (*model.TestCase, error) {
	tc, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("test case not found")
		}
		return nil, err
	}
	if tc.UserID != userID {
		return nil, errors.New("permission denied")
	}

	if req.Name != nil {
		tc.Name = *req.Name
	}
	if req.Description != nil {
		tc.Description = *req.Description
	}
	if req.Protocol != nil {
		tc.Protocol = *req.Protocol
	}
	if req.Method != nil {
		tc.Method = *req.Method
	}
	if req.Path != nil {
		tc.Path = *req.Path
	}
	if req.Headers != nil {
		tc.Headers = *req.Headers
	}
	if req.Body != nil {
		tc.Body = *req.Body
	}
	if req.BodyType != nil {
		tc.BodyType = *req.BodyType
	}
	if req.Variables != nil {
		tc.Variables = *req.Variables
	}
	if req.ValidateRules != nil {
		tc.ValidateRules = *req.ValidateRules
	}
	if req.ExtractRules != nil {
		tc.ExtractRules = *req.ExtractRules
	}
	if req.Needs != nil {
		tc.Needs = *req.Needs
	}

	return tc, s.repo.Update(tc)
}

func (s *CaseService) Delete(id, userID uint) error {
	tc, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("test case not found")
		}
		return err
	}
	if tc.UserID != userID {
		return errors.New("permission denied")
	}
	return s.repo.Delete(id)
}

func (s *CaseService) fillCase(tc *model.TestCase, req *dto.CreateCaseReq, userID uint, isCreate bool) *model.TestCase {
	tc.CaseKey = req.CaseKey
	tc.Name = req.Name
	if isCreate {
		tc.UserID = userID
	}
	tc.Protocol = defaultStr(tc.Protocol, req.Protocol, "http")
	tc.Method = req.Method
	tc.Path = req.Path

	if req.Headers != nil {
		tc.Headers = req.Headers
	}
	if req.Body != nil {
		tc.Body = req.Body
	}
	tc.BodyType = defaultStr(tc.BodyType, req.BodyType, "json")
	if req.Variables != nil {
		tc.Variables = req.Variables
	}
	if req.ValidateRules != nil {
		tc.ValidateRules = req.ValidateRules
	}
	if req.ExtractRules != nil {
		tc.ExtractRules = req.ExtractRules
	}
	if req.Needs != nil {
		tc.Needs = req.Needs
	}
	return tc
}

func defaultStr(existing, newVal, def string) string {
	if existing != "" {
		return existing
	}
	if newVal != "" {
		return newVal
	}
	return def
}
```

- [ ] **Step 4: Create case handler**

```go
// server/handler/case_handler.go
package handler

import (
	"strconv"
	"zest-server/dto"
	"zest-server/service"
	"zest-server/util"

	"github.com/gin-gonic/gin"
)

type CaseHandler struct {
	svc *service.CaseService
}

func NewCaseHandler(svc *service.CaseService) *CaseHandler {
	return &CaseHandler{svc: svc}
}

func (h *CaseHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	userID := c.GetUint("user_id")
	cases, total, err := h.svc.List(userID, page, pageSize)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, gin.H{"list": cases, "total": total})
}

func (h *CaseHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	tc, err := h.svc.FindByID(uint(id))
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, tc)
}

func (h *CaseHandler) Create(c *gin.Context) {
	var req dto.CreateCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	tc, err := h.svc.Create(&req, userID)
	if err != nil {
		util.Error(c, 400, util.ErrBusiness, err.Error())
		return
	}
	util.Success(c, tc)
}

func (h *CaseHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	var req dto.UpdateCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	tc, err := h.svc.Update(uint(id), userID, &req)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, tc)
}

func (h *CaseHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	userID := c.GetUint("user_id")
	if err := h.svc.Delete(uint(id), userID); err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, nil)
}
```

- [ ] **Step 5: Add case routes to router**

In `server/router/router.go`, add after environment routes:
```go
caseRepo := repository.NewCaseRepo(db)
caseSvc := service.NewCaseService(caseRepo)
caseH := handler.NewCaseHandler(caseSvc)

cases := api.Group("/cases")
cases.Use(middleware.AuthRequired())
{
	cases.GET("", caseH.List)
	cases.GET("/:id", caseH.Get)
	cases.POST("", caseH.Create)
	cases.PUT("/:id", caseH.Update)
	cases.DELETE("/:id", caseH.Delete)
}
```

---

## Phase 2: Execution Pipeline

Tasks T10-T14 cover RabbitMQ integration, Zest serve mode, job service, and frontend execution page. To be detailed when Phase 1 completes.

## Phase 3: Suite + Reports

Tasks T15-T18 cover suite CRUD, dependency orchestration, and reporting. To be detailed when Phase 2 completes.

---

## Summary

| Phase | Tasks | Files | Goal |
|-------|-------|-------|------|
| Phase 1 | 1-9 | ~25 files | Auth + CRUD working |
| Phase 2 | 10-14 | ~10 files | End-to-end execution |
| Phase 3 | 15-18 | ~10 files | Suite + reports |
