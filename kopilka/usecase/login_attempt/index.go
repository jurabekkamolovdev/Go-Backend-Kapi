package loginattempt

import (
	"fmt"
	LoginRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/usecase/interfaces"
	"kapilka/regos/regos_api/retail/customer"
)

type LoginUseCase struct {
	LoginUseCase LoginRepository.LoginAttemptRepositoryInterface
}

func NewLoginUseCase(loginRepository LoginRepository.LoginAttemptRepositoryInterface) interfaces.LoginAttemptUseCaseInterface {
	return &LoginUseCase{
		LoginUseCase: loginRepository,
	}
}

func (l *LoginUseCase) CreateLoginAttempt(loginAttempt *kapilka_request.Attempt) error {
	if loginAttempt.Phone == "" {
		return fmt.Errorf("telefon nomer korsatilmagan")
	}
	customers, err := customer.CheckCustomer(loginAttempt.Phone)
	
	// Если запрос к Regos вернул ошибку — возвращаем её
	if err != nil {
		return err
	}
	// Если клиент не найден (nil)
	if customers == nil {
		loginAttempt.Code = 123456
		customers = &models.Attempt{
			Phone: loginAttempt.Phone,
			Code:  loginAttempt.Code,
		}
		
		// сохраняем новый логин попытку
		user, err := l.LoginUseCase.CreateLoginAttempt(customers)
		if err != nil {
			return err
		}
		loginAttempt.ID = user.ID
		loginAttempt.Phone = user.Phone
		loginAttempt.Code = user.Code
		loginAttempt.CreatedAt = user.CreatedAt.Unix()
		return nil
	}
	customers.Code = 123456
	if err := l.LoginUseCase.SaveLoginAttempt(customers); err != nil {
		return err
	}
	// Если клиент найден
	loginAttempt.ID = customers.ID
	loginAttempt.Phone = customers.Phone
	loginAttempt.Code = customers.Code
	loginAttempt.CreatedAt = customers.CreatedAt.Unix()

	return nil
}
 