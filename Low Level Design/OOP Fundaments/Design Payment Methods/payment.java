// Define an abstract Payment class that stores the reference, method,
// and amount; declares fee(); and implements settlement() and receipt().
//
// Implement CardPayment, UpiPayment, and WalletPayment as subclasses.
// PaymentGateway is provided. Do not modify it.

abstract class Payment {
    double amount;
    String reference;
    String method;

    Payment(String reference, double amount, String method) {
        this.reference = reference;
        this.amount = amount;
        this.method = method;
    }

    abstract double fee(); 
    double settlement() {
        return amount - fee();
    }
    String receipt() {
        return String.format("%s (%s): charged $%.02f, fee $%.02f, settled $%.02f", reference, method, amount, fee(), settlement());
    }
}

class CardPayment extends Payment {

    CardPayment(String reference, double amount) {
        super(reference, amount, "Card");
    }

    @Override
    double fee() {
        return .02 * amount;
    }
}

class UpiPayment extends Payment {

    UpiPayment(String reference, double amount) {
        super(reference, amount, "UPI");
    }

    @Override
    double fee() {
        return 0;
    }
}

class WalletPayment extends Payment {

    WalletPayment(String reference, double amount) {
        super(reference, amount, "Wallet");
    }

    @Override
    double fee() {
        return Math.min(.01 * amount, 10.0);
    }
}

class PaymentGateway {
    private final List<Payment> payments = new ArrayList<>();

    public PaymentGateway() {
    }

    public int addCard(String reference, double amount) {
        payments.add(new CardPayment(reference, amount));
        return payments.size() - 1;
    }

    public int addUpi(String reference, double amount) {
        payments.add(new UpiPayment(reference, amount));
        return payments.size() - 1;
    }

    public int addWallet(String reference, double amount) {
        payments.add(new WalletPayment(reference, amount));
        return payments.size() - 1;
    }

    public double fee(int index) {
        return payments.get(index).fee();
    }

    public double settlement(int index) {
        return payments.get(index).settlement();
    }

    public String receipt(int index) {
        return payments.get(index).receipt();
    }

    public double totalFees() {
        double total = 0;
        for (Payment payment : payments) {
            total += payment.fee();
        }
        return total;
    }
}

/**
 * Your PaymentGateway object will be instantiated and called as such:
 * PaymentGateway obj = new PaymentGateway();
 * int param_1 = obj.addCard(reference, amount);
 * int param_2 = obj.addUpi(reference, amount);
 * int param_3 = obj.addWallet(reference, amount);
 * double param_4 = obj.fee(index);
 * double param_5 = obj.settlement(index);
 * String param_6 = obj.receipt(index);
 * double param_7 = obj.totalFees();
 */