package task

import "errors"

type Service interface {
	GetTasks(userID uint, page, limit int, completed *bool) ([]Task, int64, error)
	CreateTask(userID uint, title string) error
	UpdateTask(userID uint, id uint, title string, completed bool) error
	DeleteTask(userID uint, id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) GetTasks(userID uint, page, limit int, completed *bool) ([]Task, int64, error) {
	offset := (page - 1) * limit
	return s.repo.FindAll(userID, limit, offset, completed)
}

func (s *service) CreateTask(userID uint, title string) error {
	return s.repo.Create(&Task{
		Title:  title,
		UserID: userID,
	})
}

func (s *service) UpdateTask(userID uint, id uint, title string, completed bool) error {
	task, err := s.repo.FindByID(id, userID)
	if err != nil {
		return errors.New("task not found")
	}

	task.Title = title
	task.Completed = completed
	return s.repo.Update(task)
}

func (s *service) DeleteTask(userID uint, id uint) error {
	return s.repo.Delete(id, userID)
}
