package logincomplete

import (
	"kapilka/kopilka/config/store"
	loginComplete "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type LoginUseCase struct {
	LoginUseCase loginComplete.LoginCompleteRepositoryInterface
}

func NewLoginUseCase(logincomplete loginComplete.LoginCompleteRepositoryInterface) interfaces.LoginCompleteUseCaseInterface {
	return &LoginUseCase{
		LoginUseCase: logincomplete,
	}
}

func (l *LoginUseCase) LoginComplete(loginComplete *kapilka_request.Attempt) (*kapilka_response.User, error) {
	resp, err := l.LoginUseCase.CheckAttempt(loginComplete.Phone)
	if err != nil {
		return nil, err
	}
	if resp.Code != loginComplete.Code {
		if resp.CompleteTriesCount == 3 {
			return nil, err
		}else {
			if err = l.LoginUseCase.SaveTry(resp); err != nil {
				return nil, err
			}
		}
	}
	user := &models.User{
		Phone: resp.Phone,
		Lang: "uz",
		CreatedAt: time.Now(),
	}
	if err = l.LoginUseCase.CreateUser(user); err != nil {
		return nil, err
	}
	token, err := CreateToken(user.ID)
	if err != nil {
		return nil,err
	}
	user.Token = token
	if err = l.LoginUseCase.SaveUser(user); err != nil {
		return nil, err
	}
	response := &kapilka_response.User{
		ID: user.ID,
		Phone: user.Phone,
		CreatedAt: user.CreatedAt.Unix(),
		Token: token,
	}
	return response, nil
}

func CreateToken(arg uint) (string, error) {
	clam := jwt.MapClaims{
		"user_id": arg,
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, clam)
	s, _ := store.LoadConfig()
	confg := s.GetJwtkey()
	return token.SignedString([]byte(confg))
}