package tokencheck

import (
	TokenCheckRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/usecase/interfaces"

	"github.com/google/uuid"
)

type TokenCheckUseCase struct {
	TokenCheckUseCase TokenCheckRepository.TokenCheckRepositoryInterface
}

func NewTokenCheckUseCase(token TokenCheckRepository.TokenCheckRepositoryInterface) interfaces.TokenCheckUseCaseInterface {
	return &TokenCheckUseCase{
		TokenCheckUseCase: token,
	}
}

func (t *TokenCheckUseCase) TokenCheck(ID uint, deviceID uuid.UUID) error {
	if err := t.TokenCheckUseCase.TokenCheck(ID, deviceID); err != nil {
		return err
	}
	return nil
}