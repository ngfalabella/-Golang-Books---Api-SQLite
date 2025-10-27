// package store

// import (
// 	"aprende-golang/internal/model"
// 	"database/sql"
// )

// type Store interface {
// 	GetAll() ([]*model.Book, error)
// 	GetById(id int) (*model.Book, error)
// 	Create(book *model.Book) (*model.Book, error)
// 	Update(id int, libro *model.Book) (*model.Book, error)
// 	Delete(id int) error
// }

// type store struct {
// 	db *sql.DB
// }


// func New( bd *sql.DB ) Store {
// 	return &store{db: bd}
// }

// func (s *store ) GetAll() ([]*model.Book ,  error ){
// 	q := `SELECT id,title, author FROM books`

// 	rows ,err := s.db.Query(q)

// 	if err != nil {
// 		return nil , err
// 	}

// 	defer rows.Close()

// 	var libros []*model.Book

// 	for rows.Next() {
// 		var b *model.Book
// 		if err := rows.Scan(&b.ID, &b.Name, &b.Author); err != nil {
// 			return nil, err
// 		}
// 		libros =  append(libros, b )
// 	}
// 	return libros , nil

// 	//bolerplate que es 
// } 


// func ( s *store) GetById (id int) ( *model.Book , error ){
// 	q:= `SELECT id,title,author FROM books WHERE id = ?`
// 	var b *model.Book 
// 	err := s.db.QueryRow(q,id).Scan(&b.ID , &b.Name, &b.Author)
// 	if err != nil {
// 		return nil , err
// 	}
// 	return b , nil
// }


// func ( s *store ) Create (libro *model.Book ) (*model.Book , error) {
// 	q:= "INSERT INTO TABLE books ( title,author) VALUES(?,?)"

// 	resp,err :=  s.db.Exec(q , libro.Name , libro.Author )

// 	if err != nil {
// 		return nil , err
// 	}

// 	id , err := resp.LastInsertId()

// 	if err != nil {
// 		return nil , err
// 	}

// 	libro.ID = int(id)

// 	return libro,nil
	
// }



// func (s *store ) Update( id int, libro *model.Book ) (*model.Book , error ) {
// 	q:= `UPDATE books SET title = ? , author = ? , WHERE id = ?`

// 	_, err := s.db.Exec(q , libro.Name , libro.Author , id)

// 	if err != nil {
// 		return nil , err
// 	}
// 	libro.ID = id

// 	return libro , nil
// }


// func ( s *store ) Delete( id int , libro *model.Book) error {
// 	q := "DELETE from books WHERE id = ? "

// 	_ , err := s.db.Exec(q)

// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }


package store

import (
	"aprende-golang/internal/model"
	"database/sql"
	"fmt"
)

type Store interface {
	GetAll() ([]*model.Book, error)
	GetById(id int) (*model.Book, error)
	Create(book *model.Book) (*model.Book, error)
	Update(id int, libro *model.Book) (*model.Book, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(bd *sql.DB) Store {
	return &store{db: bd}
}

func (s *store) GetAll() ([]*model.Book, error) {
	q := `SELECT id, title, author FROM books`

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var libros []*model.Book

	for rows.Next() {
		var b model.Book
		if err := rows.Scan(&b.ID, &b.Name, &b.Author); err != nil {
			return nil, err
		}
		libros = append(libros, &b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return libros, nil
}

func (s *store) GetById(id int) (*model.Book, error) {
	q := `SELECT id, title, author FROM books WHERE id = ?`

	var b model.Book
	if err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Name, &b.Author); err != nil {
		return nil, err 
	}
	return &b, nil
}

func (s *store) Create(libro *model.Book) (*model.Book, error) {
	q := "INSERT INTO books (title, author) VALUES (?, ?)"

	resp, err := s.db.Exec(q, libro.Name, libro.Author)
	if err != nil {
		return nil, err
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	libro.ID = int(id)
	return libro, nil
}

func (s *store) Update(id int, libro *model.Book) (*model.Book, error) {
	q := `UPDATE books SET title = ?, author = ? WHERE id = ?`

	res, err := s.db.Exec(q, libro.Name, libro.Author, id)
	if err != nil {
		return nil, err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if aff == 0 {
		return nil, fmt.Errorf("no book found with id %d", id)
	}

	libro.ID = id
	return libro, nil
}

func (s *store) Delete(id int) error {
	q := "DELETE FROM books WHERE id = ?"

	res, err := s.db.Exec(q, id)
	if err != nil {
		return err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return fmt.Errorf("no book found with id %d", id)
	}

	return nil
}
