package server

import (
	"context"
	"io"
	"net/http"
	"os"

	v1 "gitlab.calendaria.team/services/bff/admin/api/bff-admin/v1"
	"gitlab.calendaria.team/services/bff/admin/internal/conf"
	"gitlab.calendaria.team/services/bff/admin/internal/service"
	media_v1 "gitlab.calendaria.team/services/media/api/media/v1"
	"gitlab.calendaria.team/services/utils/v1/jwt"
	metrics "gitlab.calendaria.team/services/utils/v1/middlewares/metrics"
	auth "gitlab.calendaria.team/services/utils/v2/middlewares/auth"
	u_tracing "gitlab.calendaria.team/services/utils/v2/tracing"

	"github.com/gabriel-vasile/mimetype"
	prom "github.com/go-kratos/kratos/contrib/metrics/prometheus/v2"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/handlers"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/genproto/googleapis/api/httpbody"
)

const APP_ID = "admin"

var _metricSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
	Namespace: "server",
	Subsystem: "requests",
	Name:      "duration_sec",
	Help:      "server requests duratio(sec).",
	Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.250, 0.5, 1},
}, []string{"kind", "operation"})

var _metricRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
	Namespace: "server",
	Subsystem: "requests",
	Name:      "code_total",
	Help:      "The total number of processed requests",
}, []string{"kind", "operation", "code", "reason"})

var _activeRequests = prometheus.NewGaugeVec(prometheus.GaugeOpts{
	Namespace: "server",
	Subsystem: "requests",
	Name:      "active_requests",
	Help:      "The total number of active requests",
}, []string{"kind", "operation"})

func NewWhiteListMatcher() selector.MatchFunc {
	whiteList := make(map[string]struct{})
	whiteList["/bff_admin.v1.BffIam/AuthByPhone"] = struct{}{}
	whiteList["/bff_admin.v1.BffIam/AuthByCode"] = struct{}{}
	whiteList["/bff_admin.v1.BffTenants/ShownInvite"] = struct{}{}
	whiteList["/bff_admin.v1.BffTenants/DeclineInvite"] = struct{}{}
	return func(_ context.Context, operation string) bool {
		if _, ok := whiteList[operation]; ok {
			return false
		}
		return true
	}
}

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	c *conf.Bootstrap,
	jwtp *jwt.JwtProcessor,
	media *service.BffMediaService,
	iam *service.BffIamService,
	rbac *service.BffRbacService,
	tenants *service.BffTenantsService,
	tracer *u_tracing.Tracer,
) *khttp.Server {
	err := tracer.Initialize()
	if err != nil {
		panic(err)
	}

	var opts = []khttp.ServerOption{
		khttp.Middleware(
			recovery.Recovery(),
			metadata.Server(),
			tracing.Server(),
			selector.Server(
				auth.Server(jwtp),
				auth.BffMetaServer(jwtp, APP_ID),
			).
				Match(NewWhiteListMatcher()).
				Build(),
			metrics.Server(
				metrics.WithSeconds(prom.NewHistogram(_metricSeconds)),
				metrics.WithRequests(prom.NewCounter(_metricRequests)),
				metrics.WithGauge(prom.NewGauge(_activeRequests)),
			),
		),
		khttp.RequestDecoder(func(r *http.Request, v interface{}) error {
			_, ok := khttp.CodecForRequest(r, "Content-Type")
			if ok {
				return khttp.DefaultRequestDecoder(r, v)
			}

			file, err := io.ReadAll(r.Body)
			if err != nil {
				return errors.BadRequest("CODEC", err.Error())
			}
			defer r.Body.Close()

			contentType := mimetype.Detect(file).String()
			if contentType == "application/octet-stream" && r.Header.Get("Content-Type") != "" {
				contentType = r.Header.Get("Content-Type")
			}

			if _, ok := v.(*media_v1.UploadMediaRequest); ok {
				v.(*media_v1.UploadMediaRequest).FileName = r.Header.Get("X-File-Name")
				v.(*media_v1.UploadMediaRequest).FilePath = r.Header.Get("X-File-Path")
				v.(*media_v1.UploadMediaRequest).Content = &httpbody.HttpBody{
					ContentType: contentType,
					Data:        file,
				}
			}
			return nil
		}),
	}
	if c.Server.Http.Network != "" {
		opts = append(opts, khttp.Network(c.Server.Http.Network))
	}
	if c.Server.Http.Addr != "" {
		opts = append(opts, khttp.Address(c.Server.Http.Addr))
	}
	if c.Server.Http.Timeout != nil {
		opts = append(opts, khttp.Timeout(c.Server.Http.Timeout.AsDuration()))
	}

	debug := os.Getenv("DEBUG")
	if debug != "" {
		opts = append(opts, khttp.Filter(handlers.CORS(
			handlers.AllowCredentials(),
			handlers.AllowedOrigins([]string{"*"}),
			handlers.AllowedMethods([]string{"GET", "PUT", "POST", "DELETE"}),
			handlers.AllowedHeaders([]string{"Content-Type", "Authorization", "Origin", "Accept", "Keep-Alive", "User-Agent", "X-Requested-With", "If-Modified-Since", "Cache-Control"}),
		)))
	}

	srv := khttp.NewServer(opts...)

	v1.RegisterBffMediaHTTPServer(srv, media)
	v1.RegisterBffIamHTTPServer(srv, iam)
	v1.RegisterBffRbacHTTPServer(srv, rbac)
	v1.RegisterBffTenantsHTTPServer(srv, tenants)

	registerTechRoutes(srv)

	return srv
}

func registerTechRoutes(s *khttp.Server) {
	prometheus.MustRegister(_metricSeconds, _metricRequests, _activeRequests)

	s.Handle("/metrics", promhttp.Handler())
}
