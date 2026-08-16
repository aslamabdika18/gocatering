package menu

type Usecase struct {
	repository *Repository
}

func NewUsecase(repository *Repository) *Usecase {
	return &Usecase{
		repository: repository,
	}
}

func (u *Usecase) Create(req CreateRequest) (*Menu, error) {
	menu := &Menu{
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	if err := u.repository.Create(menu); err != nil {
		return nil, err
	}

	return menu, nil
}

func (u *Usecase) FindAll() ([]Menu, error) {
	return u.repository.FindAll()
}

func (u *Usecase) FindByID(id int) (*Menu, error) {
	return u.repository.FindByID(id)
}

func (u *Usecase) Update(id int, req UpdateRequest) (*Menu, error) {
	return u.repository.Update(id, req)
}

func (u *Usecase) Delete(id int) error {
	return u.repository.Delete(id)
}
