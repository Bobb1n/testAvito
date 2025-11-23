package server

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"testAvito/internal/transport/http/handlers"
	"testAvito/internal/usecase"
	"testAvito/internal/transport/http/middleware"
	"testAvito/pkg/logger"
)

var (
	defaultHeaderTimeout = time.Second * 5
)

type Server struct {
	srv *http.Server
	log logger.Logger
}

func NewServer(port int, log logger.Logger) *Server {
	srv := http.Server{
		Addr:              ":" + strconv.Itoa(port),
		Handler:           nil,
		ReadHeaderTimeout: defaultHeaderTimeout,
	}

	return &Server{
		srv: &srv,
		log: log,
	}
}

func (s *Server) RegisterHandlers(
	teamService usecase.TeamService,
	userService usecase.UserService,
	pullRequestService usecase.PullRequestService,
	statsService usecase.StatsService,
) error {
	handler := handlers.NewHandlerFacade(teamService, userService, pullRequestService, statsService, s.log)

	mux := http.NewServeMux()

	mux.HandleFunc("/team/add", handler.CreateTeam)
	mux.HandleFunc("/team/get", handler.GetTeam)
	mux.HandleFunc("/team/update", handler.UpdateTeam)
	mux.HandleFunc("/team/deactivate", handler.DeactivateTeamUsers)

	mux.HandleFunc("/users/setIsActive", handler.SetUserActive)
	mux.HandleFunc("/users/getReview", handler.GetUserReviews)

	mux.HandleFunc("/pullRequest/create", handler.CreatePullRequest)
	mux.HandleFunc("/pullRequest/merge", handler.MergePullRequest)
	mux.HandleFunc("/pullRequest/reassign", handler.ReassignReviewer)

	mux.HandleFunc("/stats", handler.GetStats)

	mux.HandleFunc("/health", handler.Health)

	s.srv.Handler = middleware.RecoveryMiddleware(s.log)(middleware.LoggingMiddleware(s.log)(mux))

	return nil
}

func (s *Server) Start() error {
	return s.srv.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
