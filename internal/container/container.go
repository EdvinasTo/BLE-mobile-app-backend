package container

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"nectere/internal/auth"
	"nectere/internal/domain/admin"
	"nectere/internal/domain/connection"
	"nectere/internal/domain/connectiontype"
	"nectere/internal/domain/friendrequest"
	"nectere/internal/domain/group"
	"nectere/internal/domain/groupfeature"
	"nectere/internal/domain/presence"
	"nectere/internal/domain/session"
	"nectere/internal/domain/stats"
	"nectere/internal/domain/user"
)

type Container struct {
	Auth           *auth.Handler
	User           *user.Handler
	Connection     *connection.Handler
	FriendRequest  *friendrequest.Handler
	ConnectionType *connectiontype.Handler
	Group          *group.Handler
	GroupFeature   *groupfeature.Handler
	Session        *session.Handler
	Presence       *presence.Handler
	Stats          *stats.Handler
	Admin          *admin.Handler
}

func New(db *pgxpool.Pool, jwtSecret string) *Container {
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)

	connectionRepo := connection.NewRepository(db)
	connectionService := connection.NewService(connectionRepo)
	friendRequestService := friendrequest.NewService(friendrequest.NewRepository(db))

	connectionTypeRepo := connectiontype.NewRepository(db)
	connectionTypeService := connectiontype.NewService(connectionTypeRepo)

	groupService := group.NewService(group.NewRepository(db))
	sessionService := session.NewService(session.NewRepository(db))
	presenceService := presence.NewService(userRepo, connectionService, sessionService)
	statsService := stats.NewService(sessionService)
	adminService := admin.NewService(userRepo, sessionService)
	authService := auth.NewService(userRepo, jwtSecret, db)

	return &Container{
		Auth:           auth.NewHandler(authService),
		User:           user.NewHandler(userService),
		Connection:     connection.NewHandler(connectionService),
		FriendRequest:  friendrequest.NewHandler(friendRequestService),
		ConnectionType: connectiontype.NewHandler(connectionTypeService),
		Group:          group.NewHandler(groupService),
		GroupFeature:   groupfeature.NewHandler(db),
		Session:        session.NewHandler(sessionService),
		Presence:       presence.NewHandler(presenceService),
		Stats:          stats.NewHandler(statsService),
		Admin:          admin.NewHandler(adminService),
	}
}
