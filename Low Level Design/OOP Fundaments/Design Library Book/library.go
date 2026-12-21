type Book struct {
    title string
	author string
	isbn string
	isAvailable bool
}

func Constructor(title string, author string, isbn string) Book {
    return Book {
		title: title, 
		author: author,
		isbn: isbn,
		isAvailable: true,
	}
}

func (this *Book) Borrow() bool {
    if this.isAvailable {
		this.isAvailable = false
		return true
	}
	return false
}

func (this *Book) ReturnBook() bool {
    if this.isAvailable {
		return false
	}
	this.isAvailable = true
	return true
}

func (this *Book) IsAvailable() bool {
    return this.isAvailable
}

func (this *Book) GetInfo() string {
    base := fmt.Sprintf("%s by %s (ISBN: %s) - ", this.title, this.author, this.isbn)
	if this.isAvailable {
		return base + "Available"
	} else {
		return base + "Borrowed"
	}
}

/**
 * Your Book object will be instantiated and called as such:
 * obj := Constructor(title, author, isbn);
 * param_1 := obj.Borrow();
 * param_2 := obj.ReturnBook();
 * param_3 := obj.IsAvailable();
 * param_4 := obj.GetInfo();
 */