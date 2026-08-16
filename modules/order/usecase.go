package order

type Usecase struct {
	repository *Repository
}

func NewUsecase(repository *Repository) *Usecase {
	return &Usecase{
		repository: repository,
	}
}

func (u *Usecase) Create(req CreateRequest) (*Order, error) {
	return u.repository.Create(req)
}

func (u *Usecase) FindAll() ([]Order, error) {
	return u.repository.FindAll()
}

func (u *Usecase) FindByID(id int) (*Order, error) {
	return u.repository.FindByID(id)
}

func (u *Usecase) UpdateStatus(id int, status string) (*Order, error) {
	return u.repository.UpdateStatus(id, status)
}
