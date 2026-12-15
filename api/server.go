package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/nandonyata/simplebank/db/sqlc"
	"github.com/nandonyata/simplebank/token"
	"github.com/nandonyata/simplebank/util"
)

// Server define the fields for http API struct
type Server struct {
	config     util.Config
	tokenMaker token.Maker
	store      sqlc.Store
	router     *gin.Engine
}

// NewServer creates a new server instance and setup routing
func NewServer(store sqlc.Store, config util.Config) (*Server, error) {
	tokenMaker, err := token.NewPasetoMaker(config.TokenSymmetricKey)
	if err != nil {
		return nil, fmt.Errorf("cannot create token maker: %w", err)
	}

	server := &Server{
		config:     config,
		tokenMaker: tokenMaker,
		store:      store,
	}

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("currency", validCurrency)
	}

	server.setupRouter()

	return server, nil
}

func (s *Server) setupRouter() {
	router := gin.New()
	router.POST("/users", s.createUser)
	router.POST("/users/login", s.loginUser)

	router.POST("/accounts", s.createAccount)
	router.GET("/accounts", s.listAccount)
	router.GET("/accounts/:id", s.getAccount)

	router.POST("/transfers", s.createTransfer)

	s.router = router
}

// Start runs the http server in a specific address
func (s *Server) Start(address string) error {
	return s.router.Run(address)
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
