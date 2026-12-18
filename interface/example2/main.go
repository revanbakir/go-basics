package main

import "fmt"

type PaymentMethod interface {
	Pay(amount float64) error // interface in zorunlu kıldığı metod
}

type CreditCard struct {
	CardNumber string
}

type BankTransfer struct {
	IBAN string
}

func (c CreditCard) Pay(amount float64) error {
	fmt.Println("kredi kartı ile ödeme yapıldı:", amount)
	return nil
}

func (b BankTransfer) Pay(amount float64) error { // iki structta Pay() metodu var. go compiler bunların PaymentMethod interface ini karşıladığını kabul eder
	fmt.Println("havale ile ödeme yapıldı:", amount)
	return nil
}

func ProcessPayment(paymentmethod PaymentMethod, amount float64) {
	paymentmethod.Pay(amount)
}

func main() {
	creditCard := CreditCard{
		CardNumber: "1234-5678-9012-3456",
	}
	bankTransfer := BankTransfer{
		IBAN: "TR123456789012345678901234",
	}

	ProcessPayment(creditCard, 100.0)
	ProcessPayment(bankTransfer, 200.0)
}
