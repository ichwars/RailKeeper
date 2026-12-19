package api

import (
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"sync"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/buildinfo"
	"railkeeper/backend/internal/valuation"
)

type Config struct {
	BuildInfo                   *buildinfo.Info
	Version                     string
	UpdateCheckURL              string
	StaticDir                   string
	DataDir                     string
	MaxImageBytes               int64
	MaxAttachmentBytes          int64
	AllowedAttachmentExtensions map[string]struct{}
	TrustedProxyCIDRs           []string
	LocalSetupAddress           string
	Logger                      *slog.Logger
	SetupService                *application.SetupService
	AuthService                 *application.AuthService
	VehicleService              *application.VehicleService
	OverviewValuationService    *application.OverviewValuationService
	ValuationService            *valuation.Service
	MasterDataService           *application.MasterDataService
	ArticleSearch               *application.ArticleSearchService
	InventoryNumbers            *application.InventoryNumberService
	BackupService               *application.BackupService
	FileBlobService             *application.FileBlobService
	DatabaseMaintenance         *application.DatabaseMaintenanceService
	ExhibitionService           *application.ExhibitionService
	AccessoryService            *application.AccessoryService
	AccessoryAllocationService  *application.AccessoryAllocationService
	AccessoryDocumentService    *application.AccessoryDocumentService
	ECoSService                 *application.ECoSService
	DigitalCenterService        *application.DigitalCenterService
	DigitalCenterWorkspace      *application.DigitalCenterWorkspaceService
	DataTransferService         *application.DataTransferService
	SettingsService             *application.SettingsService
	RateLimitService            *application.RateLimitService
	BugReportService            *application.BugReportService
	BugReportCapability         BugReportCapability
	BugReportCapabilityControl  BugReportCapabilityControl
	PasswordResetMailer         application.PasswordResetMailer
	SMTPSettingsService         *application.SMTPSettingsService
	PublicURL                   string
	CookieSecure                bool
	WindowsStandaloneDownload   bool
	WindowsInstalled            bool
	StorageLocation             StorageLocationConfig
}

type App struct {
	buildInfo                   buildinfo.Info
	version                     string
	updateCheckURL              string
	staticDir                   string
	dataDir                     string
	maxImageBytes               int64
	maxAttachmentBytes          int64
	allowedAttachmentExtensions map[string]struct{}
	logger                      *slog.Logger
	setupService                *application.SetupService
	localSetupAddress           string
	authService                 *application.AuthService
	vehicleService              *application.VehicleService
	overviewValuationService    *application.OverviewValuationService
	valuationService            *valuation.Service
	masterDataService           *application.MasterDataService
	articleSearch               *application.ArticleSearchService
	inventoryNumbers            *application.InventoryNumberService
	backupService               *application.BackupService
	fileBlobs                   *application.FileBlobService
	databaseMaintenance         *application.DatabaseMaintenanceService
	exhibitionService           *application.ExhibitionService
	accessoryService            *application.AccessoryService
	accessoryAllocationService  *application.AccessoryAllocationService
	accessoryDocumentService    *application.AccessoryDocumentService
	ecosService                 *application.ECoSService
	digitalCenterService        *application.DigitalCenterService
	digitalCenterWorkspace      *application.DigitalCenterWorkspaceService
	dataTransferService         *application.DataTransferService
	settingsService             *application.SettingsService
	passwordResetMailer         application.PasswordResetMailer
	passwordResets              *passwordResetQueue
	smtpSettingsService         *application.SMTPSettingsService
	publicURL                   string
	cookieSecure                bool
	windowsStandaloneDownload   bool
	windowsInstalled            bool
	rateLimits                  rateLimitStore
	bugReportService            *application.BugReportService
	bugReportCapability         BugReportCapability
	bugReportCapabilityControl  BugReportCapabilityControl
	storageLocation             *storageLocationState
	trustedProxyPrefixes        []netip.Prefix
	versionCheckMu              sync.Mutex
	versionCheckCache           map[bool]cachedUpdateCheck
}

type Router struct {
	http.Handler
	passwordResets *passwordResetQueue
}

// StopPasswordResets cancels delivery and joins the worker before storage is closed.
func (r *Router) StopPasswordResets() {
	r.passwordResets.stop()
}

func NewRouter(config Config) *Router {
	info := buildinfo.Current()
	if config.BuildInfo != nil {
		info = *config.BuildInfo
	}
	if config.Logger == nil {
		config.Logger = slog.Default()
	}
	if config.DataDir == "" {
		config.DataDir = "./data"
	}
	trustedProxyPrefixes, err := parseTrustedProxyPrefixes(config.TrustedProxyCIDRs)
	if err != nil {
		config.Logger.Error("trusted proxy configuration rejected", "error", err)
		trustedProxyPrefixes = nil
	}
	app := &App{
		buildInfo:                   info,
		version:                     config.Version,
		updateCheckURL:              config.UpdateCheckURL,
		staticDir:                   config.StaticDir,
		dataDir:                     config.DataDir,
		maxImageBytes:               effectiveLimit(config.MaxImageBytes, defaultMaxImageBytes),
		maxAttachmentBytes:          effectiveLimit(config.MaxAttachmentBytes, defaultMaxAttachmentBytes),
		allowedAttachmentExtensions: effectiveAttachmentExtensions(config.AllowedAttachmentExtensions),
		logger:                      config.Logger,
		setupService:                config.SetupService,
		localSetupAddress:           config.LocalSetupAddress,
		authService:                 config.AuthService,
		vehicleService:              config.VehicleService,
		overviewValuationService:    config.OverviewValuationService,
		valuationService:            config.ValuationService,
		masterDataService:           config.MasterDataService,
		articleSearch:               config.ArticleSearch,
		inventoryNumbers:            config.InventoryNumbers,
		backupService:               config.BackupService,
		fileBlobs:                   config.FileBlobService,
		databaseMaintenance:         config.DatabaseMaintenance,
		exhibitionService:           config.ExhibitionService,
		accessoryService:            config.AccessoryService,
		accessoryAllocationService:  config.AccessoryAllocationService,
		accessoryDocumentService:    config.AccessoryDocumentService,
		ecosService:                 config.ECoSService,
		digitalCenterService:        config.DigitalCenterService,
		digitalCenterWorkspace:      config.DigitalCenterWorkspace,
		dataTransferService:         config.DataTransferService,
		settingsService:             config.SettingsService,
		passwordResetMailer:         config.PasswordResetMailer,
		smtpSettingsService:         config.SMTPSettingsService,
		publicURL:                   strings.TrimRight(strings.TrimSpace(config.PublicURL), "/"),
		cookieSecure:                config.CookieSecure,
		windowsStandaloneDownload:   config.WindowsStandaloneDownload,
		windowsInstalled:            config.WindowsInstalled,
		rateLimits:                  config.RateLimitService,
		bugReportService:            config.BugReportService,
		bugReportCapability:         normalizeBugReportCapability(config.BugReportCapability),
		bugReportCapabilityControl:  config.BugReportCapabilityControl,
		storageLocation:             newStorageLocationState(config.StorageLocation, config.DataDir),
		trustedProxyPrefixes:        trustedProxyPrefixes,
		versionCheckCache:           map[bool]cachedUpdateCheck{},
	}
	if app.rateLimits == nil {
		app.rateLimits = newRateLimiter()
	}
	if app.articleSearch == nil {
		app.articleSearch = application.NewArticleSearchService(app.masterDataService)
	}
	if app.backupService == nil {
		app.backupService = application.NewBackupService(nil, app.dataDir)
	}
	if app.ecosService == nil {
		app.ecosService = application.NewECoSService()
	}
	app.ecosService.SetBackupDataDir(app.dataDir)
	if app.digitalCenterWorkspace != nil {
		app.digitalCenterWorkspace.SetECoSBackupDataDir(app.dataDir)
	}
	if app.digitalCenterService == nil {
		app.digitalCenterService = application.NewDigitalCenterService()
	}
	if app.vehicleService != nil {
		app.vehicleService.SetImageLocalizer(app.localizeVehicleImages)
	}
	app.passwordResets = newPasswordResetQueue(app.deliverPasswordReset)

	mux := http.NewServeMux()

	app.registerRoutes(mux)
	mux.Handle("/", staticHandler(app.staticDir))

	return &Router{Handler: securityHeaders(app.csrf(mux)), passwordResets: app.passwordResets}
}
