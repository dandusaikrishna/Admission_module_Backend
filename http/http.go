package http

import (
	"net/http"

	"admission-module/http/handlers"
	"admission-module/http/middleware"
	"admission-module/services"
)

const (
	staticDir    = "static"
	staticPrefix = "/static/"
)

// SetupRoutes configures all HTTP routes and middleware.
func SetupRoutes() {
	registerStaticRoutes()
	registerLeadRoutes()
	registerCourseRoutes()
	registerCounsellorRoutes()
	registerPaymentRoutes()
	registerApplicationRoutes()
	registerDLQRoutes()
}

// handleWithCORS registers a handler on the default mux, wrapped in CORS middleware.
func handleWithCORS(pattern string, handler http.HandlerFunc) {
	http.HandleFunc(pattern, middleware.EnableCORS(handler))
}

func registerStaticRoutes() {
	fileServer := http.StripPrefix(staticPrefix, http.FileServer(http.Dir(staticDir)))
	handleWithCORS(staticPrefix, fileServer.ServeHTTP)
}

func registerLeadRoutes() {
	handleWithCORS("/upload-leads", handlers.UploadLeads)
	handleWithCORS("/leads", handlers.GetLeads)
	handleWithCORS("/create-lead", handlers.CreateLead)
}

func registerCourseRoutes() {
	handleWithCORS("/courses", handlers.GetCourses)
	handleWithCORS("/course", handlers.GetCourseByID)
	handleWithCORS("/create-course", handlers.CreateCourse)
	handleWithCORS("/update-course", handlers.UpdateCourse)
	handleWithCORS("/delete-course", handlers.DeleteCourse)
}

func registerCounsellorRoutes() {
	handleWithCORS("/counsellors", handlers.GetCounsellors)
	handleWithCORS("/create-counsellor", handlers.CreateCounsellor)
	handleWithCORS("/update-counsellor", handlers.UpdateCounsellor)
	handleWithCORS("/delete-counsellor", handlers.DeleteCounsellor)
	handleWithCORS("/assign-lead", handlers.AssignLeadToCounsellor)
}

func registerPaymentRoutes() {
	handleWithCORS("/initiate-payment", handlers.InitiatePayment)
	handleWithCORS("/verify-payment", handlers.VerifyPayment)
	handleWithCORS("/payment-status", handlers.GetPaymentStatus)

	// Razorpay webhook is server-to-server, so it deliberately has no CORS.
	http.HandleFunc("/razorpay/webhook", services.RazorpayWebhookHandler)
}

// registerApplicationRoutes covers interview and application APIs.
func registerApplicationRoutes() {
	handleWithCORS("/schedule-meet", handlers.ScheduleMeet)
	handleWithCORS("/application-action", handlers.ApplicationAction)
}

func registerDLQRoutes() {
	handleWithCORS("/api/dlq/messages", handlers.GetDLQMessages)
	handleWithCORS("/api/dlq/messages/retry/", handlers.RetryDLQMessage)
	handleWithCORS("/api/dlq/messages/resolve/", handlers.ResolveDLQMessage)
	handleWithCORS("/api/dlq/stats", handlers.GetDLQStats)
}
