package task

import "gorm.io/gorm"

type Repository interface {
	FindAll(userID uint, limit, offset int, completed *bool) ([]Task, int64, error)
	Create(task *Task) error
	Update(task *Task) error
	Delete(id uint, userID uint) error
	FindByID(id uint, userID uint) (*Task, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) FindAll(userID uint, limit, offset int, completed *bool) ([]Task, int64, error) {
	var tasks []Task
	var total int64

	query := r.db.Where("user_id = ?", userID)

	if completed != nil {
		query = query.Where("completed = ?", *completed)
	}

	query.Model(&Task{}).Count(&total)

	err := query.
		Limit(limit).
		Offset(offset).
		Order("id desc").
		Find(&tasks).Error

	return tasks, total, err
}

func (r *repository) Create(task *Task) error {
	return r.db.Create(task).Error
}

func (r *repository) FindByID(id uint, userID uint) (*Task, error) {
	var task Task
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&task).Error
	return &task, err
}

func (r *repository) Update(task *Task) error {
	return r.db.Save(task).Error
}

func (r *repository) Delete(id uint, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&Task{}).Error
}
