class BankAccount {

    private String accnum;
    private String name;
    private double balance;

    public BankAccount(String accountNumber, String ownerName) {
        accnum = accountNumber;
        name = ownerName;
        balance = 0.0;
    }
    
    public boolean deposit(double amount) {
        if (amount > 0) {
            balance += amount;
            return true;
        }
        return false;
    }
    
    public boolean withdraw(double amount) {
        if (amount > balance || amount <= 0) {
            return false;
        }
        balance -= amount;
        return true;
    }
    
    public double getBalance() {
        return balance;
    }
    
    public String getSummary() {
        return String.format("%s (%s) | Balance: $%.02f", name, accnum, getBalance());
    }
}

/**
 * Your BankAccount object will be instantiated and called as such:
 * BankAccount obj = new BankAccount(accountNumber, ownerName);
 * boolean param_1 = obj.deposit(amount);
 * boolean param_2 = obj.withdraw(amount);
 * double param_3 = obj.getBalance();
 * String param_4 = obj.getSummary();
 */