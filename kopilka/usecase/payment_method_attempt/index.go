package paymentmethodattempt

import (
	"errors"
	"fmt"
	PaymentMethodAttemptRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	paymeclient "kapilka/payme/client"
	"kapilka/payme/request"
	"kapilka/payme/response"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type PaymentMethodAttemptUseCase struct {
	PaymentMethodAttemptUseCase PaymentMethodAttemptRepository.PaymentMethodAttemptRepositoryInterface
}

type Response struct {
	result *response.ResponseCard
	resVerify *response.SentCode
	cardExpire string
	err error
}

func NewPaymentMethodAttemptUseCase(paymentMethodRepository PaymentMethodAttemptRepository.PaymentMethodAttemptRepositoryInterface) interfaces.PaymentMethodAttemptUseCaseInterface {
	return &PaymentMethodAttemptUseCase{
		PaymentMethodAttemptUseCase: paymentMethodRepository,
	}
}

func (p *PaymentMethodAttemptUseCase) PaymentMethodAttempt(req *kapilka_request.PaymentMethodRequest, userID uint) (*kapilka_response.PaymentMethodResponse, bool) {
	var cardExpire string
	if req.ExpireDay <= 9 {
		cardExpire = ("0" + strconv.Itoa(req.ExpireDay)) + strconv.Itoa(req.ExpireMonth)
	}else {
		cardExpire = strconv.Itoa(req.ExpireDay) + strconv.Itoa(req.ExpireMonth)
	}

    // 1. перед отправкой — проверяем WAIT
    last, err := p.PaymentMethodAttemptUseCase.GetLastAttempt(userID)
	var cardCreate *models.PaymentMethod
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		cardCreate = &models.PaymentMethod{
			UserID: userID,
			CardNumber: req.CardNumber,
			Expire: cardExpire,
			IsVerified: false,
		}
		if err := p.PaymentMethodAttemptUseCase.PaymentMethodCardCreate(cardCreate); err != nil {
			return nil, false
		}
	}
    if err == nil && last != nil {
		cardCreate = last
        nextTry := last.LastSent.Add(time.Duration(last.Wait) * time.Millisecond)
        if time.Now().Before(nextTry) {
            return nil, false
        }
    }
	fmt.Println(2)
    // 2. дальше твоя логика
    id := time.Now().UnixMilli()
    ch := make(chan Response, 1)
    var phone kapilka_response.PaymentMethodResponse

    go func() {
        result, resVerify, cardExpire, err := MakeCardRequest(req, id, &phone)
        ch <- Response{
            result:    result,
            resVerify: resVerify,
            cardExpire: cardExpire,
            err:       err,
        }
    }()
    res := <-ch

	if res.err != nil {
		fmt.Printf("Card request error: %v\n", res.err)
		return nil, false
	}

	// ✅ ПРОВЕРЯЕМ nil перед доступом к полям
	if res.result == nil {
		fmt.Println("Result is nil")
		return nil, false
	}

	if res.resVerify == nil {
		fmt.Println("ResVerify is nil")
		return nil, false
	}

	if res.cardExpire == "" {
		fmt.Println("CardExpire is empty")
		return nil, false
	}
    // 3. сохраняем WAIT и время последней отправки
    cardSave := &models.PaymentMethod{
		ID: cardCreate.ID,
        UserID:     userID,
		Expire: 	cardExpire,
		CardNumber: req.CardNumber,
        Token:      res.result.Card.Token,
        Wait:       res.resVerify.Wait,       // <-- PAYME wait
        LastSent:   time.Now(),               // <-- запомнили
    }

    if err := p.PaymentMethodAttemptUseCase.UpdatePaymentMethod(cardSave); err != nil {
        return nil, false
    }
    return &phone, true
}

func Convert(req *kapilka_request.PaymentMethodRequest, expire string) *request.CardCreate {
	return &request.CardCreate{
		Card: request.Card{
			Number: req.CardNumber,
			Expire: expire,
		},
		Save: req.Save,
	}
}

func ConvertVerify(token string) *request.VerifyCard {
	return &request.VerifyCard{
		Token: token,
	}
}

func MakeCardRequest(req *kapilka_request.PaymentMethodRequest, ID int64, phone *kapilka_response.PaymentMethodResponse) (*response.ResponseCard, *response.SentCode, string, error) {
	var cardExpire string
	if req.ExpireDay <= 9 {
		cardExpire = ("0" + strconv.Itoa(req.ExpireDay)) + strconv.Itoa(req.ExpireMonth)
	}else {
		cardExpire = strconv.Itoa(req.ExpireDay) + strconv.Itoa(req.ExpireMonth)
	}
	createRequest := Convert(req, cardExpire)
	client := paymeclient.Client{}
	res, err := client.Do(createRequest, ID, "cards.create")
	if err != nil {
		return nil, nil, "", err
	}
	var result response.ResponseCard
	err = res.Response(&result, phone)
	if err != nil {
		return nil, nil, "", err
	}
	verifyRequest := ConvertVerify(result.Card.Token)
	res2, err := client.Do(verifyRequest, ID, "cards.get_verify_code")
	if err != nil {
		return nil, nil, "", err
	}
	var resVerify response.SentCode
	err = res2.Response(&resVerify, phone)
	if err != nil {
		return nil, nil, "", err
	}
	return &result, &resVerify, cardExpire, nil
} 