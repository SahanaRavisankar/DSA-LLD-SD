class Book {

    private String title;
    private String author;
    private String isbn;
    private boolean borrowed;

    public Book(String title, String author, String isbn) {
        this.title = title;
        this.author = author;
        this.isbn = isbn;
        this.borrowed = false;
    }
    
    public boolean borrow() {
        if (!this.borrowed) {
            this.borrowed = true;
            return true;
        }

        return false;
    }
    
    public boolean returnBook() {
        if (!this.borrowed) {
            return false;
        }
        this.borrowed = false;
        return true;
    }
    
    public boolean isAvailable() {
        return !borrowed;
    }
    
    public String getInfo() {
        String base = String.format("%s by %s (ISBN: %s) - ", this.title, this.author, this.isbn);
        if (!this.isAvailable()) {
            return base + "Borrowed";
        } else {
            return base + "Available";
        }
    }
}

/**
 * Your Book object will be instantiated and called as such:
 * Book obj = new Book(title, author, isbn);
 * boolean param_1 = obj.borrow();
 * boolean param_2 = obj.returnBook();
 * boolean param_3 = obj.isAvailable();
 * String param_4 = obj.getInfo();
 */