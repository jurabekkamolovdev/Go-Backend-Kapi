package useredit

import (
	UserEditRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	"kapilka/regos/regos_api/retail/customer"
)

type UserEditUseCase struct {
	UserEditUseCase UserEditRepository.UserEditRepositoryInterface
}

func NewUserEditUseCase(editRepository UserEditRepository.UserEditRepositoryInterface) interfaces.UserEditUseCaseInterface {
	return &UserEditUseCase{
		UserEditUseCase: editRepository,
	}
}

func (e *UserEditUseCase) UserEdit(userEdit *kapilka_request.Attempt, userID uint) (*kapilka_response.User, error) {
	user, err := e.UserEditUseCase.GetUser(userID)
	if err != nil {
		return nil, err
	}
	id := user.ID
	user.ID = id
	user.FirstName = userEdit.FirstName
	user.LastName = userEdit.LastName
	user.Lang = userEdit.Lang
	customer, err := customer.SentBatch(user)
	if err != nil {
		return nil, err
	}
	user.CustomerID = int(customer.CustomerID)
	user.CardID = int(customer.CardID)
	if err = e.UserEditUseCase.UserEdit(user); err != nil {
		return nil, err
	}
	resp := &kapilka_response.User{
		ID: user.ID,
		Phone: user.Phone,
		FirstName: user.FirstName,
		LastName: user.LastName,
		Lang: user.Lang,
		CreatedAt: user.CreatedAt.Unix(),
	}
	return resp, nil
}
