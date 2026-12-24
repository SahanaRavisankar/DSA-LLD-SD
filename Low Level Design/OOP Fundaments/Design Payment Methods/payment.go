// Define a Payment interface with Fee(), Amount(), Reference(), and Method().
// Implement the shared settlement and receipt behavior once in
// settlementFor and receiptFor.
//
// Implement CardPayment, UpiPayment, and WalletPayment with the
// unexported fields used by the provided composite literals below.
// PaymentGateway is provided. Do not modify it.

type Payment interface {
	Amount() float64
	Reference() string
	Method() string
	Fee() float64
}

func settlementFor(p Payment) float64 {
	return p.Amount() - p.Fee()
}

func receiptFor(p Payment) string {
	return fmt.Sprintf("%s (%s): charged $%.02f, fee $%.02f, settled $%.02f", p.Reference(), p.Method(), p.Amount(), p.Fee(), settlementFor(p))
}

type CardPayment struct {
	reference string
	amount float64
}

func (c CardPayment) Amount() float64 {
	return c.amount;
}

func (c CardPayment) Fee() float64 {
	return c.amount * 0.02;
}

func (c CardPayment) Method() string {
	return "Card";
}

func (c CardPayment) Reference() string {
	return c.reference;
}

type UpiPayment struct {
	reference string
	amount float64
}

func (u UpiPayment) Amount() float64 {
	return u.amount;
}

func (u UpiPayment) Fee() float64 {
	return 0.0;
}

func (u UpiPayment) Method() string {
	return "UPI";
}

func (u UpiPayment) Reference() string {
	return u.reference;
}

type WalletPayment struct {
	reference string
	amount float64
}

func (w WalletPayment) Amount() float64 {
	return w.amount;
}

func (w WalletPayment) Fee() float64 {
	return math.Min(w.amount * .01, 10.0);
}

func (w WalletPayment) Method() string {
	return "Wallet";
}

func (w WalletPayment) Reference() string {
	return w.reference;
}

type PaymentGateway struct {
	payments []Payment
}

func Constructor() PaymentGateway {
	return PaymentGateway{payments: []Payment{}}
}

func (gateway *PaymentGateway) AddCard(reference string, amount float64) int {
	gateway.payments = append(gateway.payments, CardPayment{
		reference: reference, amount: amount,
	})
	return len(gateway.payments) - 1
}

func (gateway *PaymentGateway) AddUpi(reference string, amount float64) int {
	gateway.payments = append(gateway.payments, UpiPayment{
		reference: reference, amount: amount,
	})
	return len(gateway.payments) - 1
}

func (gateway *PaymentGateway) AddWallet(reference string, amount float64) int {
	gateway.payments = append(gateway.payments, WalletPayment{
		reference: reference, amount: amount,
	})
	return len(gateway.payments) - 1
}

func (gateway *PaymentGateway) Fee(index int) float64 {
	return gateway.payments[index].Fee()
}

func (gateway *PaymentGateway) Settlement(index int) float64 {
	return settlementFor(gateway.payments[index])
}

func (gateway *PaymentGateway) Receipt(index int) string {
	return receiptFor(gateway.payments[index])
}

func (gateway *PaymentGateway) TotalFees() float64 {
	total := 0.0
	for _, payment := range gateway.payments {
		total += payment.Fee()
	}
	return total
}

/**
 * Your PaymentGateway object will be instantiated and called as such:
 * obj := Constructor()
 * param_1 := obj.AddCard(reference, amount)
 * param_2 := obj.AddUpi(reference, amount)
 * param_3 := obj.AddWallet(reference, amount)
 * param_4 := obj.Fee(index)
 * param_5 := obj.Settlement(index)
 * param_6 := obj.Receipt(index)
 * param_7 := obj.TotalFees()
 */