package service

import (
	"context"
	"errors"
	"regexp"

	"golang.org/x/crypto/bcrypt"

	"blog-api/internal/model"
	"blog-api/internal/repository"
	"blog-api/pkg/jwt"
)

// Ошибки сервиса пользователей
var (
	ErrInvalidCredentials = errors.New("неверный email или пароль")
	ErrEmailExists        = errors.New("email уже зарегистрирован")
	ErrUsernameExists     = errors.New("username уже занят")
)

// UserService управляет бизнес-логикой пользователей
type UserService struct {
	userRepo     *repository.UserRepository
	jwtGenerator *jwt.Generator
}

// NewUserService создаёт новый экземпляр UserService
func NewUserService(userRepo *repository.UserRepository, jwtGen *jwt.Generator) *UserService {
	return &UserService{
		userRepo:     userRepo,
		jwtGenerator: jwtGen,
	}
}

// Register регистрирует нового пользователя
func (s *UserService) Register(ctx context.Context, req *model.RegisterRequest) (*model.User, string, error) {
	// Валидация входных данных
	if err := req.Validate(); err != nil {
		return nil, "", err
	}

	// Проверяем, не существует ли пользователь с таким email
	existingUser, _ := s.userRepo.GetByEmail(req.Email)
	if existingUser != nil {
		return nil, "", ErrEmailExists
	}

	// Хешируем пароль с помощью bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", errors.New("не удалось захешировать пароль")
	}

	// Создаём пользователя
	user := &model.User{
		Email:    req.Email,
		Username: req.Username,
		Password: string(hashedPassword),
	}

	if err := s.userRepo.Create(user); err != nil {
		if err == repository.ErrEmailAlreadyExists {
			return nil, "", ErrEmailExists
		}
		if err == repository.ErrUsernameAlreadyExists {
			return nil, "", ErrUsernameExists
		}
		return nil, "", err
	}

	// Генерируем JWT токен
	token, err := s.jwtGenerator.Generate(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, "", err
	}

	// Очищаем пароль перед возвратом
	user.Password = ""

	return user, token, nil
}

// Login аутентифицирует пользователя и возвращает токен
func (s *UserService) Login(ctx context.Context, req *model.LoginRequest) (*model.User, string, error) {
	// Валидация входных данных
	if err := req.Validate(); err != nil {
		return nil, "", err
	}

	// Ищем пользователя по email
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	// Генерируем JWT токен
	token, err := s.jwtGenerator.Generate(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, "", err
	}

	// Очищаем пароль перед возвратом
	user.Password = ""

	return user, token, nil
}

// ValidateToken проверяет валидность JWT токена
func (s *UserService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return s.jwtGenerator.Validate(tokenString)
}

// GetUserByID возвращает пользователя по ID
func (s *UserService) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	user.Password = ""
	return user, nil
}

// ValidateEmail проверяет корректность email
func ValidateEmail(email string) bool {
	if email == "" {
		return false
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// ValidateUsername проверяет корректность username
func ValidateUsername(username string) bool {
	if len(username) < 3 || len(username) > 50 {
		return false
	}
	// Только буквы, цифры, подчёркивания и точки
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)
	return usernameRegex.MatchString(username)
}
