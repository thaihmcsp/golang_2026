package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/thaihmcsp/golang-capstone/internal/auth"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/repository"
)

type UserService struct {
	users      *repository.UserRepository
	tokenMaker *auth.TokenMaker
	bcryptCost int
}

func NewUserService(users *repository.UserRepository, tokenMaker *auth.TokenMaker, bcryptCost int) *UserService {
	return &UserService{users: users, tokenMaker: tokenMaker, bcryptCost: bcryptCost}
}

type RegisterInput struct {
	Username string          `json:"username"`
	Email    string          `json:"email"`
	Password string          `json:"password"`
	Role     models.UserRole `json:"role"`
}
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResult struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func (s *UserService) Register(in RegisterInput) (*models.User, error) {
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	if in.Username == "" || in.Email == "" || len(in.Password) < 6 {
		return nil, errors.New("username, valid email, and password with at least 6 characters are required")
	}
	if in.Role != models.RoleManager && in.Role != models.RoleMember {
		return nil, errors.New("role must be manager or member")
	}
	existing, err := s.users.FindByEmail(in.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already exists")
	}
	hash, err := auth.HashPassword(in.Password, s.bcryptCost)
	if err != nil {
		return nil, err
	}
	user := &models.User{Username: in.Username, Email: in.Email, PasswordHash: hash, Role: in.Role}
	return user, s.users.Create(user)
}
func (s *UserService) Login(in LoginInput) (*LoginResult, error) {
	user, err := s.users.FindByEmail(strings.ToLower(strings.TrimSpace(in.Email)))
	if err != nil {
		return nil, err
	}
	if user == nil || !auth.CheckPassword(user.PasswordHash, in.Password) {
		return nil, errors.New("invalid email or password")
	}
	token, _, _, err := s.tokenMaker.Create(*user)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, User: *user}, nil
}
func (s *UserService) Logout(tokenID string, expiresAt interface{ Time() time.Time }) error {
	return nil
}
func (s *UserService) RevokeToken(tokenID string, exp time.Time) error {
	return s.users.SaveRevokedToken(&models.RevokedToken{TokenID: tokenID, ExpiresAt: exp})
}
func (s *UserService) List() ([]models.User, error) { return s.users.List() }
func (s *UserService) IsTokenRevoked(tokenID string) (bool, error) {
	return s.users.IsTokenRevoked(tokenID)
}

// BulkImportUsers parses CSV rows and creates users concurrently with a worker pool.
func (s *UserService) BulkImportUsers(ctx context.Context, reader io.Reader, workerCount int) (map[string]any, error) {
	csvReader := csv.NewReader(reader)
	rows, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("csv is empty")
	}
	start := 0
	if strings.EqualFold(strings.Join(rows[0], ","), "username,email,password,role") {
		start = 1
	}
	type job struct {
		row   int
		input RegisterInput
	}
	type result struct {
		row int
		err error
	}
	jobs := make(chan job)
	results := make(chan result)
	var wg sync.WaitGroup
	if workerCount <= 0 {
		workerCount = 5
	}
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				_, err := s.Register(j.input)
				select {
				case results <- result{row: j.row, err: err}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() { wg.Wait(); close(results) }()
	go func() {
		defer close(jobs)
		for i := start; i < len(rows); i++ {
			row := rows[i]
			if len(row) < 4 {
				results <- result{row: i + 1, err: fmt.Errorf("expected 4 columns")}
				continue
			}
			select {
			case jobs <- job{row: i + 1, input: RegisterInput{Username: row[0], Email: row[1], Password: row[2], Role: models.UserRole(row[3])}}:
			case <-ctx.Done():
				return
			}
		}
	}()
	succeeded, failed := 0, 0
	failures := []map[string]any{}
	for r := range results {
		if r.err != nil {
			failed++
			failures = append(failures, map[string]any{"row": r.row, "error": r.err.Error()})
		} else {
			succeeded++
		}
	}
	return map[string]any{"succeeded": succeeded, "failed": failed, "failures": failures}, nil
}
