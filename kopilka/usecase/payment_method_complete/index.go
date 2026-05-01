package paymentmethodcomplete

import (
	PaymentMethodRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	paymeclient "kapilka/payme/client"
	"kapilka/payme/request"
	"kapilka/payme/response"
	"time"
)

type PaymentMethodUseCase struct {
	PaymentMethodUseCase PaymentMethodRepository.PaymentMethodCompleteRepositoryInterface
}

func NewPaymentMethodCompleteUseCase(paymentMethodRepository PaymentMethodRepository.PaymentMethodCompleteRepositoryInterface) interfaces.PaymentMethodCompleteUseCaseInterface {
	return &PaymentMethodUseCase{
		PaymentMethodUseCase: paymentMethodRepository,
	}
}

func (p *PaymentMethodUseCase) PaymentMethod(req *kapilka_request.PaymentMethodRequest, userID uint) bool {
	id := time.Now().UnixMilli()
	var phone kapilka_response.PaymentMethodResponse
	token, err := p.PaymentMethodUseCase.GetToken(userID)
	if err != nil {
		return false
	}
	reqs := Convert(req, token)
	client := paymeclient.Client{}
	res, err := client.Do(reqs, id, "cards.verify")
	if err != nil {
		return false
	}
	var result response.ResponseCard
	err = res.Response(&result, &phone)
	if err != nil {
		return false
	}
	card, err := p.PaymentMethodUseCase.GetData(userID)
	if err != nil {
		return false
	}
	card.IsVerified = result.Card.Verify
	err = p.PaymentMethodUseCase.UpdateData(card)
	return err == nil
}

func Convert(req *kapilka_request.PaymentMethodRequest, token string) *request.VerifyCard {
	return &request.VerifyCard{
		Token: token,
		Code: req.Code,
	}
}