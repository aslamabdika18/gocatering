package payment

type Usecase struct {
	repository *Repository
}

func NewUsecase(repository *Repository) *Usecase {
	return &Usecase{
		repository: repository,
	}
}

func (u *Usecase) Create(req CreateRequest) (*PaymentMethod, error) {
	return u.repository.Create(req)
}

func (u *Usecase) FindAll() ([]PaymentMethod, error) {
	return u.repository.FindAll()
}

func (u *Usecase) FindByID(id int) (*PaymentMethod, error) {
	return u.repository.FindByID(id)
}

func (u *Usecase) Update(id int, req UpdateRequest) (*PaymentMethod, error) {
	return u.repository.Update(id, req)
}

func (u *Usecase) Delete(id int) error {
	return u.repository.Delete(id)
}
