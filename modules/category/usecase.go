package category

type Usecase struct {
	repository *Repository
}

func NewUsecase(repository *Repository) *Usecase {
	return &Usecase{
		repository: repository,
	}
}

func (u *Usecase) Create(req CreateRequest) (*Category, error) {
	category := &Category{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := u.repository.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (u *Usecase) FindAll() ([]Category, error) {
	return u.repository.FindAll()
}

func (u *Usecase) FindByID(id int) (*Category, error) {
	return u.repository.FindByID(id)
}

func (u *Usecase) Update(id int, req UpdateRequest) (*Category, error) {
	return u.repository.Update(id, req)
}

func (u *Usecase) Delete(id int) error {
	return u.repository.Delete(id)
}
