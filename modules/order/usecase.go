package order

type Usecase struct {
	repository *Repository
}

func NewUsecase(repository *Repository) *Usecase {
	return &Usecase{
		repository: repository,
	}
}

func (u *Usecase) Create(
	userID int,
	req CreateRequest,
) (*Order, error) {
	return u.repository.Create(
		userID,
		req,
	)
}

func (u *Usecase) FindAll(
	userID int,
	role string,
) ([]Order, error) {
	return u.repository.FindAll(
		userID,
		role,
	)
}

func (u *Usecase) FindByID(
	id int,
	userID int,
	role string,
) (*Order, error) {
	return u.repository.FindByID(
		id,
		userID,
		role,
	)
}

func (u *Usecase) UpdateStatus(
	id int,
	status string,
) (*Order, error) {
	return u.repository.UpdateStatus(
		id,
		status,
	)
}
