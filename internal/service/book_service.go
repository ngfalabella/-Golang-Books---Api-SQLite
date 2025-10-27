package service

import (
	"aprende-golang/internal/model"
	"aprende-golang/internal/store"
	"errors"
)

type Logger interface {
	Log(msg , error string )
}

type Service struct{
	store store.Store
	
}

func New(s store.Store) * Service {
	return &Service{ 
		store : s ,	
	}
}

func ( s *Service) GetAllBooks () ([]*model.Book , error) {
	
	libros,err := s.store.GetAll()
	if err != nil {		
		return nil,err
	}
	return libros ,nil
}

func ( s *Service) GetBookByID ( id int) (*model.Book , error) {
	return s.store.GetById(id)
}


func( s *Service) CreateBook( book model.Book ) ( *model.Book , error) {
	if book.Name == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}
	return s.store.Create(&book)
}

func ( s *Service ) UpdateBook(  id int , book model.Book ) (*model.Book ,error) {
	if book.Name == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}
	return s.store.Update(id , &book)
}


func ( s *Service ) DeleteBook( id int ) error {
	return s.store.Delete(id)
}