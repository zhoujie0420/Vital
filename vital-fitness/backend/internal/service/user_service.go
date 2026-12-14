package service

import (
	"errors"
	"strings"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidUsername    = errors.New("用户名长度需在 3 到 30 个字符之间")
	ErrInvalidPassword    = errors.New("密码长度不能少于 6 位")
	ErrUsernameExists     = errors.New("该用户名已被注册")
	ErrEmailExists        = errors.New("该邮箱已被注册")
	ErrInvalidCredentials = errors.New("用户名或密码错误")
)

type UserService struct {
	userDAO *dao.UserDAO
}

func NewUserService() *UserService {
	return &UserService{userDAO: dao.NewUserDAO()}
}

// ValidateCredentials 校验注册输入合法性
func ValidateRegisterInput(username, password string) error {
	u := strings.TrimSpace(username)
	if len(u) < 3 || len(u) > 30 {
		return ErrInvalidUsername
	}
	if len(password) < 6 {
		return ErrInvalidPassword
	}
	return nil
}

// HashPassword 对明文密码进行 bcrypt 哈希
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// VerifyPassword 校验明文密码与哈希是否匹配
func VerifyPassword(hashedPassword, plainPassword string) bool {
	if hashedPassword == "" || plainPassword == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword)) == nil
}

// Register 账号密码注册（用于 Web 端登录）
func (s *UserService) Register(req *model.RegisterRequest) (*model.User, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(req.Email)
	nickname := strings.TrimSpace(req.Nickname)

	if err := ValidateRegisterInput(username, req.Password); err != nil {
		return nil, err
	}
	if s.userDAO.ExistsByUsername(username) {
		return nil, ErrUsernameExists
	}
	if email != "" && s.userDAO.ExistsByEmail(email) {
		return nil, ErrEmailExists
	}
	if email == "" {
		email = username + "@vital.local"
	}
	if nickname == "" {
		nickname = username
	}

	hashed, err := HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	user := &model.User{
		OpenID:   nil,
		Username: username,
		Email:    email,
		Password: hashed,
		Nickname: nickname,
	}
	if err := s.userDAO.Create(user); err != nil {
		return nil, errors.New("注册失败，请稍后重试")
	}
	return user, nil
}

// Login 账号/邮箱 + 密码登录
func (s *UserService) Login(req *model.PasswordLoginRequest) (*model.User, error) {
	identifier := strings.TrimSpace(req.Username)
	if identifier == "" || req.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.userDAO.FindByUsername(identifier)
	if err != nil {
		user, err = s.userDAO.FindByEmail(identifier)
		if err != nil {
			return nil, ErrInvalidCredentials
		}
	}

	if !VerifyPassword(user.Password, req.Password) {
		return nil, ErrInvalidCredentials
	}
	return user, nil
}

// BindAccount 为已登录用户绑定/修改 Web 端登录用户名和密码
func (s *UserService) BindAccount(userID uint, req *model.BindAccountRequest) (*model.UserProfile, error) {
	username := strings.TrimSpace(req.Username)
	if err := ValidateRegisterInput(username, req.Password); err != nil {
		return nil, err
	}

	user, err := s.userDAO.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	if existing, err := s.userDAO.FindByUsername(username); err == nil && existing.ID != user.ID {
		return nil, ErrUsernameExists
	}

	hashed, err := HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	if err := s.userDAO.UpdateFields(userID, map[string]interface{}{
		"username": username,
		"password": hashed,
	}); err != nil {
		return nil, errors.New("绑定账号失败")
	}

	return s.GetProfile(userID)
}

func (s *UserService) GetProfile(userID uint) (*model.UserProfile, error) {
	user, err := s.userDAO.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	return &model.UserProfile{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		Phone:        user.Phone,
		Avatar:       user.Avatar,
		Nickname:     user.Nickname,
		Gender:       user.Gender,
		Height:       user.Height,
		Weight:       user.Weight,
		TargetWeight: user.TargetWeight,
		HasPassword:  user.Password != "",
		CreatedAt:    user.CreatedAt,
	}, nil
}
