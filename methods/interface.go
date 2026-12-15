package main

// checkout procedures using interfaces in golang

import "fmt"

type Payment interface {	// payment interface
	Pay(amount float64)
}

type UPI struct {	// UPI struct
	VPA string
}

type Card struct {	// Card struct
	CardNumber string
}

type NetBanking struct {	// NetBanking struct
	BankName string
}

func (u UPI) Pay(amount float64) {
	fmt.Println("Paid using UPI: ", amount)
}

func (c Card) Pay(amount float64) {
	fmt.Println("Paid using Card: ", amount)
}

func (n NetBanking) Pay(amount float64) {
	fmt.Println("Paid using NetBanking: ", amount)
}

func Checkout (p Payment, amount float64) {
	p.Pay(amount)
}

func main() {

		upi := UPI{VPA: "john@upi"}
		card := Card{CardNumber: "1234-5678-9012-3456"}
		netBanking := NetBanking{BankName: "HDFC"}

		Checkout(upi, 1000)
		Checkout(card, 2000)
		Checkout(netBanking, 3000)

}