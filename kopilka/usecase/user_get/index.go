package userget

import (
	"fmt"
	UserGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type UserGetUseCase struct {
	UserGetUseCase UserGetRepository.UserGetRepositoryInterface
}

func NewUserGetUseCase(user UserGetRepository.UserGetRepositoryInterface) interfaces.UserGetUseCaseInterface {
	return &UserGetUseCase{
		UserGetUseCase: user,
	}
}

func (u *UserGetUseCase) UserGet(ID uint) (*kapilka_response.RUser, error) {
	if ID <= 0 {
		return nil, fmt.Errorf("xatolik")
	}
	data, err := u.UserGetUseCase.UserGet(ID)
	if err != nil {
		return nil, err
	}
	user := &kapilka_response.RUser{
		ID: data.ID,
		Phone: data.Phone,
		Lang: data.Lang,
		FirstName: data.FirstName,
		LastName: data.LastName,
		CreatedAt: data.CreatedAt.Unix(),
	}
	return user, nil
}