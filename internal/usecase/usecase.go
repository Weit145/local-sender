package usecase

import (
	"github.com/Weit145/local-sender/internal/usecase/port"
)

type Usecase struct {
	con  port.Messager
	disc port.Discover
}

func NewUsecase(con port.Messager, disc port.Discover) *Usecase {
	return &Usecase{con: con, disc: disc}
}
