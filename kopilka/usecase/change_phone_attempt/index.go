package changephoneattempt

import (
	ChangeRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/usecase/interfaces"
	"time"
)

type ChangeUseCase struct {
	ChangeUseCase ChangeRepository.ChangePhoneAttemptRepository
}

func NewChangeRepository(changeRepository ChangeRepository.ChangePhoneAttemptRepository) interfaces.ChangePhoneAttemptUseCaseInterface {
	return &ChangeUseCase{
		ChangeUseCase: changeRepository,
	}
}

func (c *ChangeUseCase) Change(change *kapilka_request.ChangePhoneAttempt, ID uint) error {
	req := &models.ChangePhoneAttempt{
		NewPhone: change.NewPhone,
		Code: 234567,
		CreatedAt: time.Now(),
		UserID: ID,
	}
	if err := c.ChangeUseCase.Change(req); err != nil {
		return err
	}
	change.ID = req.ID
	change.NewPhone = req.NewPhone
	change.Code = req.Code
	return nil
}