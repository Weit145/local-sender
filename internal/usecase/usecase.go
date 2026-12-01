package usecase

import (
	"github.com/Weit145/local-sender/internal/usecase/port"
)

type Usecase struct {
	con  port.Connect
	disc port.Discover
}

func NewUsecase(con port.Connect, disc port.Discover) *Usecase {
	return &Usecase{con: con, disc: disc}
}
