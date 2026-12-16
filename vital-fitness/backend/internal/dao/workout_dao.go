package dao

import (
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"

	"gorm.io/gorm"
)

type WorkoutDAO struct {
	db *gorm.DB
}

func NewWorkoutDAO() *WorkoutDAO {
	return &WorkoutDAO{db: utils.GetDB()}
}

func (d *WorkoutDAO) Create(workout *model.Workout) error {
	return d.db.Create(workout).Error
}

func (d *WorkoutDAO) FindByID(id uint, userID uint) (*model.Workout, error) {
	var workout model.Workout
	err := d.db.Preload("Exercise").Where("id = ? AND user_id = ?", id, userID).First(&workout).Error
	return &workout, err
}

func (d *WorkoutDAO) FindByUserID(userID uint, category string, page, pageSize int) ([]model.Workout, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}

	var workouts []model.Workout
	var total int64

	base := d.db.Session(&gorm.Session{}).Model(&model.Workout{}).Where("workouts.user_id = ?", userID)
	if category != "" && category != "全部" && category != "undefined" {
		base = base.Joins("JOIN exercises ON exercises.id = workouts.exercise_id AND exercises.deleted_at IS NULL").
			Where("exercises.category = ?", category)
	}

	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Session(&gorm.Session{}).
		Preload("Exercise").
		Order("workouts.workout_date DESC, workouts.created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&workouts).Error

	return workouts, total, err
}

func (d *WorkoutDAO) Update(workout *model.Workout) error {
	return d.db.Save(workout).Error
}

func (d *WorkoutDAO) Delete(id uint, userID uint) error {
	return d.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Workout{}).Error
}

func (d *WorkoutDAO) FindAllByExercise(userID uint, exerciseID uint) ([]model.Workout, error) {
	var workouts []model.Workout
	err := d.db.Session(&gorm.Session{}).Preload("Exercise").
		Where("user_id = ? AND exercise_id = ?", userID, exerciseID).
		Order("workout_date DESC, created_at DESC").
		Find(&workouts).Error
	return workouts, err
}

// Exercise 相关（仅返回系统公共动作与当前用户的自定义动作）
func (d *WorkoutDAO) FindAllExercises(userID uint, category string) ([]model.Exercise, error) {
	var exercises []model.Exercise
	query := d.db.Session(&gorm.Session{}).Model(&model.Exercise{}).
		Where("user_id IS NULL OR user_id = 0 OR user_id = ?", userID)
	if category != "" && category != "全部" && category != "undefined" {
		query = query.Where("category = ?", category)
	}
	err := query.Order("is_custom DESC, category, id ASC").Find(&exercises).Error
	return exercises, err
}

func (d *WorkoutDAO) CreateExercise(exercise *model.Exercise) error {
	return d.db.Create(exercise).Error
}

func (d *WorkoutDAO) DeleteCustomExercise(id uint, userID uint) (int64, error) {
	res := d.db.Where("id = ? AND user_id = ? AND is_custom = ?", id, userID, true).Delete(&model.Exercise{})
	return res.RowsAffected, res.Error
}
