package service

import (
	"errors"
	"math"
	"strings"
	"time"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidUsername    = errors.New("用户名长度需在 3 到 30 个字符之间")
	ErrInvalidPassword    = errors.New("密码长度不能少于 6 位")
	ErrUsernameExists     = errors.New("该用户名已被注册")
	ErrEmailExists        = errors.New("该邮箱已被注册")
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrWeChatAlreadyBound = errors.New("当前微信已绑定其他账号")
)

const DefaultWeeklyWorkoutGoal = 4

// EffectiveWeeklyGoal 归一化每周训练目标（1-14 场，默认 4）
func EffectiveWeeklyGoal(goal int) int {
	if goal >= 1 && goal <= 14 {
		return goal
	}
	return DefaultWeeklyWorkoutGoal
}

// EffectiveWaterGoal 归一化每日饮水目标（优先用户自定义 500-6000ml，其次按体重×35ml 推荐，兜底 2000ml）
func EffectiveWaterGoal(goal int, weightKg float64) int {
	if goal >= 500 && goal <= 6000 {
		return goal
	}
	if weightKg >= 30 && weightKg <= 200 {
		rec := int(math.Round((weightKg*35.0)/50.0) * 50)
		if rec < 1500 {
			rec = 1500
		}
		if rec > 4000 {
			rec = 4000
		}
		return rec
	}
	return DefaultDailyWaterGoalML
}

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
		ID:                user.ID,
		Username:          user.Username,
		Email:             user.Email,
		Phone:             user.Phone,
		Avatar:            user.Avatar,
		Nickname:          user.Nickname,
		Gender:            user.Gender,
		Height:            user.Height,
		Weight:            user.Weight,
		TargetWeight:      user.TargetWeight,
		WeeklyWorkoutGoal: EffectiveWeeklyGoal(user.WeeklyWorkoutGoal),
		DailyWaterGoal:    EffectiveWaterGoal(user.DailyWaterGoal, user.Weight),
		WorkoutSchedule:   user.WorkoutSchedule,
		HasPassword:       user.Password != "",
		HasWeChat:         user.OpenID != nil && *user.OpenID != "",
		CreatedAt:         user.CreatedAt,
	}, nil
}

// BindWeChatOpenID 将微信 openid 绑定到已存在的 Web 账号（避免小程序首次登录新建分裂账号）
func (s *UserService) BindWeChatOpenID(userID uint, openID string) (*model.User, error) {
	openID = strings.TrimSpace(openID)
	if openID == "" {
		return nil, errors.New("无效的微信标识")
	}
	if existing, err := s.userDAO.FindByOpenID(openID); err == nil && existing.ID != userID {
		return nil, ErrWeChatAlreadyBound
	}
	if err := s.userDAO.UpdateFields(userID, map[string]interface{}{"open_id": openID}); err != nil {
		return nil, errors.New("绑定微信失败")
	}
	return s.userDAO.FindByID(userID)
}

// ExportUserData 导出当前用户的全部个人数据（用于隐私合规查阅与数据可携带权）
func (s *UserService) ExportUserData(userID uint) (map[string]interface{}, error) {
	profile, err := s.GetProfile(userID)
	if err != nil {
		return nil, err
	}
	db := utils.GetDB()
	var workouts []model.Workout
	var templates []model.WorkoutTemplate
	var weights []model.WeightRecord
	var diets []model.DietRecord
	var dietPlans []model.DietPlan
	var water []model.WaterRecord
	var customFoods []model.Food
	var customExercises []model.Exercise
	var mealCombos []model.MealCombo

	db.Preload("Exercise").Where("user_id = ?", userID).Order("workout_date DESC").Find(&workouts)
	db.Where("user_id = ?", userID).Order("id DESC").Find(&templates)
	db.Where("user_id = ?", userID).Order("record_date DESC").Find(&weights)
	db.Where("user_id = ?", userID).Order("record_date DESC").Find(&diets)
	db.Where("user_id = ?", userID).Order("id DESC").Find(&dietPlans)
	db.Where("user_id = ?", userID).Order("record_date DESC").Find(&water)
	db.Where("user_id = ? AND is_custom = ?", userID, true).Order("id DESC").Find(&customFoods)
	db.Where("user_id = ? AND is_custom = ?", userID, true).Order("id DESC").Find(&customExercises)
	db.Where("user_id = ?", userID).Order("id DESC").Find(&mealCombos)

	return map[string]interface{}{
		"exported_at":       time.Now().Format(time.RFC3339),
		"app":               "Vital Fitness",
		"profile":           profile,
		"workouts":          workouts,
		"workout_templates": templates,
		"weight_records":    weights,
		"diet_records":      diets,
		"diet_plans":        dietPlans,
		"meal_combos":       mealCombos,
		"water_records":     water,
		"custom_foods":      customFoods,
		"custom_exercises":  customExercises,
	}, nil
}

// DeleteAccount 彻底注销当前用户账号及关联业务数据
func (s *UserService) DeleteAccount(userID uint) error {
	db := utils.GetDB()
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.Workout{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.WorkoutTemplate{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.WeightRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.DietRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.DietPlan{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.WaterRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.MealCombo{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.APIToken{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND is_custom = ?", userID, true).Delete(&model.Food{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND is_custom = ?", userID, true).Delete(&model.Exercise{}).Error; err != nil {
			return err
		}
		// 解除 open_id / username 唯一占用后再软删除账号，允许用户日后重新注册
		suffix := "_deleted_" + time.Now().Format("20060102150405")
		if err := tx.Model(&model.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
			"open_id":  nil,
			"username": gorm.Expr("CONCAT(username, ?)", suffix),
		}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", userID).Delete(&model.User{}).Error
	})
}
