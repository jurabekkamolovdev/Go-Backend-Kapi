package paymentmethoddelete

import (
	PaymentMethodDeleteRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/usecase/interfaces"
)

type PaymentMethodDeleteUseCase struct {
	PaymentMethodDeleteUseCase PaymentMethodDeleteRepository.PaymentMethodDeleteRepositoryInterface
}

func NewPaymentMethodDeleteUsaCase(payment PaymentMethodDeleteRepository.PaymentMethodDeleteRepositoryInterface) interfaces.PaymentMethodDeleteUseCaseInterface {
	return &PaymentMethodDeleteUseCase{
		PaymentMethodDeleteUseCase: payment,
	}
}

func (p *PaymentMethodDeleteUseCase) PaymentMethodDelete(ID uint) error {
	if err := p.PaymentMethodDeleteUseCase.PaymentMethodDelete(ID); err != nil {
		return err
	}
	return nil
}