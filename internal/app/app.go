package app

import (
	"context"
	"net/http"

	"github.com/Nihal1203/oms/internal/authenticate"
	orderdomain "github.com/Nihal1203/oms/internal/order"
	ordersqlc "github.com/Nihal1203/oms/internal/order/sqlc"
	goaordertransport "github.com/Nihal1203/oms/internal/transport/goa/order"
	users "github.com/Nihal1203/oms/internal/transport/goa/user"
	"github.com/Nihal1203/oms/internal/user"
	usersqlc "github.com/Nihal1203/oms/internal/user/sqlc"
	goahttp "goa.design/goa/v3/http"

	goaorderhttp "github.com/Nihal1203/oms/gen/http/order/server"
	guserhttp "github.com/Nihal1203/oms/gen/http/user/server"
	goaorderservice "github.com/Nihal1203/oms/gen/order"
	guserservice "github.com/Nihal1203/oms/gen/user"
)

type App struct {
	server *http.Server
}

func Run(ctx context.Context) error {

	pgconn, err := connectPostgres(ctx)
	if err != nil {
		return err
	}

	redisconn, err := connectRedis(ctx)
	if err != nil {
		return err
	}

	mux := goahttp.NewMuxer()

	redisRepsoitory := user.NewRedisService(redisconn)
	userRepository := user.NewUserSqlcService(usersqlc.New(pgconn))
	userService := user.NewUserService(userRepository, redisRepsoitory)
	userEndpoint := guserservice.NewEndpoints(users.New(userService))
	userHandler := guserhttp.New(userEndpoint, mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, nil)
	guserhttp.Mount(mux, userHandler)

	authenticator := authenticate.NewAuthenticator(redisconn)
	orderRepositry := orderdomain.NewOrderSqlcService(ordersqlc.New(pgconn))
	orderService := orderdomain.NewOrderService(orderRepositry)
	orderEndpoint := goaorderservice.NewEndpoints(goaordertransport.New(orderService))
	orderHandler := goaorderhttp.New(orderEndpoint, mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, nil)
	orderHandler.Use(authenticator.Middleware)
	goaorderhttp.Mount(mux, orderHandler)

	return http.ListenAndServe(":3000", corsMiddleware(mux))

}

func corsMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			return
		}

		h.ServeHTTP(w, r)
	})
}
