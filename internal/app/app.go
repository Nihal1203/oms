package app

import (
	"context"
	"net/http"

	users "github.com/Nihal1203/oms/internal/transport/goa/user"
	"github.com/Nihal1203/oms/internal/user"
	usersqlc "github.com/Nihal1203/oms/internal/user/sqlc"
	goahttp "goa.design/goa/v3/http"

	guserhttp "github.com/Nihal1203/oms/gen/http/user/server"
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
