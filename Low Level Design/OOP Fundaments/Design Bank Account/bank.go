type BankAccount struct {
    accnum string
	name string
	balance float64
}

func Constructor(accountNumber string, ownerName string) BankAccount {
    return BankAccount {
		accnum: accountNumber,
		name: ownerName,
		balance: 0.0,
	}
}

func (this *BankAccount) Deposit(amount float64) bool {
    if amount > 0 {
		this.balance += amount
		return true
	}
	return false
}

func (this *BankAccount) Withdraw(amount float64) bool {
    if this.balance >= amount && amount > 0 {
		this.balance -= amount
		return true
	}
	return false
}

func (this *BankAccount) GetBalance() float64 {
    return this.balance
}

func (this *BankAccount) GetSummary() string {
    return fmt.Sprintf("%s (%s) | Balance: $%.02f", this.name, this.accnum, this.balance)
}

/**
 * Your BankAccount object will be instantiated and called as such:
 * obj := Constructor(accountNumber, ownerName);
 * param_1 := obj.Deposit(amount);
 * param_2 := obj.Withdraw(amount);
 * param_3 := obj.GetBalance();
 * param_4 := obj.GetSummary();
 */