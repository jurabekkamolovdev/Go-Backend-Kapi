package paymentmethodget

import (
	PaymentmethodGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type PaymentMethodUseCase struct {
	PaymentMethodUseCase PaymentmethodGetRepository.PaymentMethodGetRepositoryInterface
}

func NewPaymentMethodGetUseCase(p PaymentmethodGetRepository.PaymentMethodGetRepositoryInterface) interfaces.PaymentMethodGetUseCaseInterface {
	return &PaymentMethodUseCase{
		PaymentMethodUseCase: p,
	}
}

func (p *PaymentMethodUseCase) PaymentMethodGet(ID uint) (*kapilka_response.PaymentMethod, error) {
	data, err := p.PaymentMethodUseCase.PaymentMethodGet(ID)
	if err != nil {
		return nil, err
	}
	result := &kapilka_response.PaymentMethod{
		ID: data.ID,
		UserID: data.UserID,
		Number: data.CardNumber,
		Expire: data.Expire,
		IsVerified: data.IsVerified,
	}
	return result, nil
}