package changephonecomplete

import (
	ChangePhoneCompleteRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type ChangePhoneCompleteUseCase struct {
	ChangePhoneCompleteUseCase ChangePhoneCompleteRepository.ChangePhoneCompleteRepositoryInterface
}

func NewChangePhoneCompleteUseCase(changeRepository ChangePhoneCompleteRepository.ChangePhoneCompleteRepositoryInterface) interfaces.ChangePhoneCompleteUseCaseInterface {
	return &ChangePhoneCompleteUseCase{
		ChangePhoneCompleteUseCase: changeRepository,
	}
}

func (c *ChangePhoneCompleteUseCase) Complete(complete *kapilka_request.ChangePhoneAttempt, id uint) (*kapilka_response.User, error) {
	change, err := c.ChangePhoneCompleteUseCase.GetAttempt(id)
	if err != nil {
		return nil, err
	}
	user, err := c.ChangePhoneCompleteUseCase.GetUser(id)
	if err != nil {
		return nil, err
	}
	if complete.Code != change.Code {
		if change.CompleteTriesCount == 3 {
			return nil, err
		}else {
			if err = c.ChangePhoneCompleteUseCase.Complete(change); err != nil {
				return nil, err
			}
		}
	}
	user.Phone = change.NewPhone
	if err = c.ChangePhoneCompleteUseCase.SaveUser(user); err != nil {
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