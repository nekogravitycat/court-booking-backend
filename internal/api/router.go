package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/nekogravitycat/court-booking-backend/internal/announcement"
	annHttp "github.com/nekogravitycat/court-booking-backend/internal/announcement/http"
	"github.com/nekogravitycat/court-booking-backend/internal/auth"
	"github.com/nekogravitycat/court-booking-backend/internal/booking"
	bookingHttp "github.com/nekogravitycat/court-booking-backend/internal/booking/http"
	"github.com/nekogravitycat/court-booking-backend/internal/child"
	childHttp "github.com/nekogravitycat/court-booking-backend/internal/child/http"
	"github.com/nekogravitycat/court-booking-backend/internal/coach"
	coachHttp "github.com/nekogravitycat/court-booking-backend/internal/coach/http"
	"github.com/nekogravitycat/court-booking-backend/internal/course"
	courseHttp "github.com/nekogravitycat/court-booking-backend/internal/course/http"
	"github.com/nekogravitycat/court-booking-backend/internal/favorite"
	favoriteHttp "github.com/nekogravitycat/court-booking-backend/internal/favorite/http"
	"github.com/nekogravitycat/court-booking-backend/internal/file"
	fileHttp "github.com/nekogravitycat/court-booking-backend/internal/file/http"
	"github.com/nekogravitycat/court-booking-backend/internal/lineauth"
	"github.com/nekogravitycat/court-booking-backend/internal/location"
	locHttp "github.com/nekogravitycat/court-booking-backend/internal/location/http"
	"github.com/nekogravitycat/court-booking-backend/internal/notification"
	notificationHttp "github.com/nekogravitycat/court-booking-backend/internal/notification/http"
	"github.com/nekogravitycat/court-booking-backend/internal/organization"
	orgHttp "github.com/nekogravitycat/court-booking-backend/internal/organization/http"
	"github.com/nekogravitycat/court-booking-backend/internal/pickup"
	pickupHttp "github.com/nekogravitycat/court-booking-backend/internal/pickup/http"
	"github.com/nekogravitycat/court-booking-backend/internal/resource"
	resHttp "github.com/nekogravitycat/court-booking-backend/internal/resource/http"
	"github.com/nekogravitycat/court-booking-backend/internal/session"
	"github.com/nekogravitycat/court-booking-backend/internal/skilllevel"
	skillHttp "github.com/nekogravitycat/court-booking-backend/internal/skilllevel/http"
	"github.com/nekogravitycat/court-booking-backend/internal/skillrating"
	skillRatingHttp "github.com/nekogravitycat/court-booking-backend/internal/skillrating/http"
	"github.com/nekogravitycat/court-booking-backend/internal/sports"
	sportsHttp "github.com/nekogravitycat/court-booking-backend/internal/sports/http"
	"github.com/nekogravitycat/court-booking-backend/internal/trust"
	trustHttp "github.com/nekogravitycat/court-booking-backend/internal/trust/http"
	"github.com/nekogravitycat/court-booking-backend/internal/user"
	userHttp "github.com/nekogravitycat/court-booking-backend/internal/user/http"
)

// Config holds all dependencies required to initialize the router.
type Config struct {
	IsProduction        bool
	ProdOrigins         string
	UserService         user.Service
	OrgService          organization.Service
	LocService          location.Service
	ResService          resource.Service
	BookingService      booking.Service
	AnnService          announcement.Service
	SportsService       sports.Service
	SkillLevelService   skilllevel.Service
	PickupService       pickup.Service
	SkillRatingService  skillrating.Service
	NotificationService notification.Service
	FavoriteService     favorite.Service
	CoachService        coach.Service
	CoachGroupService   coach.GroupService
	ChildService        child.Service
	CourseService       course.Service
	PaymentService      course.PaymentService
	AttendanceService   course.AttendanceService
	TrustService        trust.Service
	FileService         file.Service
	SessionService      session.Service
	SessionCookie       auth.SessionCookie
	JWTManager          *auth.JWTManager
	LineClient          lineauth.Client // nil disables LINE login
}

// maxRequestBodyBytes caps the size of any incoming request body. It must
// comfortably fit the largest legitimate payload (a 5MB image upload plus
// multipart overhead) while still blocking multi-hundred-MB abuse.
const maxRequestBodyBytes = 10 << 20 // 10 MiB

// NewRouter initializes the HTTP router engine using the provided config.
func NewRouter(cfg Config) *gin.Engine {
	// Set Gin mode
	if cfg.IsProduction {
		gin.SetMode(gin.ReleaseMode)
	}

	registerCustomValidators()

	r := gin.New()

	// Global Middleware
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
		c.Next()
	})

	// CORS
	config := cors.DefaultConfig()

	// Parse allowed origins from config
	var allowedOrigins []string
	for _, o := range strings.Split(cfg.ProdOrigins, ",") {
		if o = strings.TrimSpace(o); o != "" {
			allowedOrigins = append(allowedOrigins, o)
		}
	}

	var originAllowed func(origin string) bool
	if cfg.IsProduction {
		// Production: Strict mode, only allow exact domain match
		config.AllowOrigins = allowedOrigins
		originAllowed = func(origin string) bool {
			for _, o := range allowedOrigins {
				if o == origin {
					return true
				}
			}
			return false
		}
	} else {
		// Dev / Local: Allow all origins
		originAllowed = func(origin string) bool { return true }
		config.AllowOriginFunc = originAllowed
	}
	// Frontends authenticate with the session cookie, so credentialed requests
	// must be allowed (cors rejects this together with wildcard origins).
	config.AllowCredentials = true

	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Auth Middleware. The session and active-status checks run on every
	// authenticated request so logged-out sessions and suspended / soft-deleted
	// accounts lose access immediately.
	lookupAccount := func(ctx context.Context, userID, sessionID string) (auth.Account, error) {
		live, err := cfg.SessionService.IsActive(ctx, sessionID, userID)
		if err != nil {
			return auth.Account{}, err
		}
		if !live {
			return auth.Account{}, session.ErrInvalidSession
		}
		a, err := cfg.UserService.GetAccount(ctx, userID)
		if err != nil {
			return auth.Account{}, err
		}
		return auth.Account{IsActive: a.IsActive, IsSystemAdmin: a.IsSystemAdmin}, nil
	}
	authMiddleware := auth.AuthRequired(cfg.JWTManager, lookupAccount)
	sysAdminMiddleware := RequireSystemAdmin()
	// Optional auth for public endpoints that personalize their response when a
	// valid token is present but never require one.
	optionalAuthMiddleware := auth.AuthOptional(cfg.JWTManager, lookupAccount)

	// Initialize Handlers (Injecting Services from cfg)
	fileHandler := fileHttp.NewHandler(cfg.FileService)
	userHandler := userHttp.NewHandler(cfg.UserService, cfg.SessionService, cfg.SessionCookie, cfg.JWTManager, cfg.FileService, fileHandler, cfg.LineClient)
	orgHandler := orgHttp.NewHandler(cfg.OrgService, cfg.FileService, fileHandler)
	locHandler := locHttp.NewHandler(cfg.LocService, cfg.OrgService, cfg.FileService, fileHandler)
	resHandler := resHttp.NewHandler(cfg.ResService, cfg.LocService, cfg.OrgService, cfg.BookingService, cfg.FileService, fileHandler)
	bookingHandler := bookingHttp.NewHandler(cfg.BookingService)
	annHandler := annHttp.NewHandler(cfg.AnnService)
	sportsHandler := sportsHttp.NewHandler(cfg.SportsService)
	skillHandler := skillHttp.NewHandler(cfg.SkillLevelService)
	pickupHandler := pickupHttp.NewHandler(cfg.PickupService, cfg.UserService)
	favoriteHandler := favoriteHttp.NewHandler(cfg.FavoriteService)
	skillRatingHandler := skillRatingHttp.NewHandler(cfg.SkillRatingService)
	notificationHandler := notificationHttp.NewHandler(cfg.NotificationService)
	coachHandler := coachHttp.NewHandler(cfg.CoachService, cfg.CoachGroupService)
	childHandler := childHttp.NewHandler(cfg.ChildService)
	courseHandler := courseHttp.NewHandler(cfg.CourseService, cfg.PaymentService, cfg.AttendanceService)
	trustHandler := trustHttp.NewHandler(cfg.TrustService)

	// Register Routes
	v1 := r.Group("/v1")
	{
		v1.GET("/version", VersionInfo)

		fileHttp.RegisterRoutes(v1, fileHandler, authMiddleware)
		userHttp.RegisterRoutes(v1, userHandler, authMiddleware, sysAdminMiddleware, RequireAllowedOrigin(originAllowed, cfg.IsProduction))
		orgHttp.RegisterRoutes(v1, orgHandler, authMiddleware, sysAdminMiddleware)
		locHttp.RegisterRoutes(v1, locHandler, authMiddleware)
		resHttp.RegisterRoutes(v1, resHandler, authMiddleware)
		bookingHttp.RegisterRoutes(v1, bookingHandler, authMiddleware)
		annHttp.RegisterRoutes(v1, annHandler, authMiddleware, sysAdminMiddleware)
		sportsHttp.RegisterRoutes(v1, sportsHandler, authMiddleware, sysAdminMiddleware)
		skillHttp.RegisterRoutes(v1, skillHandler, authMiddleware, sysAdminMiddleware)
		pickupHttp.RegisterRoutes(v1, pickupHandler, authMiddleware, optionalAuthMiddleware)
		favoriteHttp.RegisterRoutes(v1, favoriteHandler, authMiddleware)
		skillRatingHttp.RegisterRoutes(v1, skillRatingHandler, authMiddleware)
		notificationHttp.RegisterRoutes(v1, notificationHandler, authMiddleware, sysAdminMiddleware)
		coachHttp.RegisterRoutes(v1, coachHandler, authMiddleware, optionalAuthMiddleware, sysAdminMiddleware)
		childHttp.RegisterRoutes(v1, childHandler, authMiddleware)
		courseHttp.RegisterRoutes(v1, courseHandler, authMiddleware, optionalAuthMiddleware)
		trustHttp.RegisterRoutes(v1, trustHandler, authMiddleware, sysAdminMiddleware)
	}

	return r
}
