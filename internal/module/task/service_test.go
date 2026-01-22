package task

type fakeRepo struct {
	tasks []Task
}

func (f *fakeRepo) Create(task *Task) error {
	f.tasks = append(f.tasks, *task)
	return nil
}

// func TestCreateTask(t *testing.T) {
// 	repo := &fakeRepo{}
// 	service := NewService(repo)

// 	err := service.CreateTask(1, "Learn Go")

// 	assert.Nil(t, err)
// 	assert.Equal(t, 1, len(repo.tasks))
// }
