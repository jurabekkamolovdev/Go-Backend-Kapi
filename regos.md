# Запуск проекта

С начала надо код sql запустить и создать таблицы код находится на *sql/main.sql*.

С этой командой инициалзируется модули проекта.
```
go mod tidy
```

С этой командой запускается сам проект.
```
go run cmd/main.go
```

На маршруты запросы отправляются в таком же виде как была перечислено в postman. Реализованна маршрутов пока до ***Item/Get***.

Сам процесс установки Go на ПК:
```
sudo apt install golang-go
```
```
wget https://go.dev/dl/go1.24.2.linux-amd64.tar.gz -O go.tar.gz
```
```
sudo tar -xzvf go.tar.gz -C /usr/local
```
```
echo export PATH=$HOME/go/bin:/usr/local/go/bin:$PATH >> ~/.profile
```
```
source ~/.profile
```
```
go version
```

В случаи выхода такой ошибка.
```
2025/09/22 10:51:15 /home/linux/kopilka/store/store.go:21
[error] failed to initialize database, got error failed to connect to `user=linux database=kapilka`: 127.0.0.1:5432 (localhost): failed SASL auth: FATAL: password authentication failed for user "linux" (SQLSTATE 28P01)
Error init data base  error init database: failed to connect to `user=linux database=kapilka`: 127.0.0.1:5432 (localhost): failed SASL auth: FATAL: password authentication failed for user "linux" (SQLSTATE 28P01)
```
Набурите в кансоле эту команду.
```
echo export USER="postgres"
```