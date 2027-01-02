// Package httpapi is the versioned JSON API (/v1). The SvelteKit server is
// just one client of it; the Flutter app will be another. Business rules live
// here, never in the frontends.
package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/authn"
	"a09f/api/internal/jobs"
	"a09f/api/internal/notify"
	"a09f/api/internal/storage"
	"a09f/api/internal/store"
)

type Server struct {
	pool        *pgxpool.Pool
	q           *store.Queries
	verifier    *authn.Verifier
	jobs        *jobs.Client
	notify      *notify.Notifier
	store       *storage.Store
	frontendURL string
	profiles    profileCache
	exports     chan struct{} // the PDFs and ZIPs of items being made, a few at a time (export.go)
}

func New(pool *pgxpool.Pool, verifier *authn.Verifier, jobsClient *jobs.Client, media *storage.Store, frontendURL string) *Server {
	q := store.New(pool)
	return &Server{
		pool: pool, q: q, verifier: verifier, jobs: jobsClient, store: media, frontendURL: frontendURL,
		exports: make(chan struct{}, exportsAtOnce),
		notify:  notify.New(q, jobsClient, frontendURL),
	}
}

func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), limitBody(maxRequestBody), refuseNUL())
	r.HandleMethodNotAllowed = true
	// No proxy is trusted for the client address: X-Forwarded-For from a
	// client cannot spoof c.ClientIP() (today only used in logs).
	_ = r.SetTrustedProxies(nil)

	r.GET("/healthz", s.healthz)

	v1 := r.Group("/v1", s.verifier.Optional(), s.ensureProfile())

	// Readable without signing in when a workshop is public.
	v1.GET("/workshops/:slug", s.getWorkshop)
	v1.GET("/profiles/:handle", s.getPublicProfile)
	v1.GET("/discover/workshops", s.discoverWorkshops)
	v1.GET("/sitemap", s.sitemap)
	v1.GET("/sitemap/:section/:file", s.sitemapFile)
	v1.GET("/workshops/:slug/assets", s.listWorkshopAssets)
	v1.GET("/assets/:id", s.getAsset)
	v1.GET("/workshops/:slug/log", s.listWorkshopLog)
	v1.GET("/workshops/:slug/feed", s.listWorkshopFeed)
	v1.GET("/feed", s.listGlobalFeed)
	v1.GET("/search", s.search)
	v1.GET("/help", s.listHelpWanted)
	v1.GET("/models", s.listBrands)
	v1.GET("/models/:brand", s.getBrand)
	v1.GET("/models/:brand/:model", s.getModel)
	v1.GET("/tags", s.listTags)
	v1.GET("/tags/:name", s.getTag)
	v1.GET("/workshops/:slug/logbook", s.listWorkshopLogbook)
	v1.GET("/assets/:id/log", s.listAssetLog)
	v1.GET("/assets/:id/story", s.itemStory)
	// Comments: an entry with its thread, or a thread (?entry=, 0: the item's discussion).
	v1.GET("/assets/:id/log/:entry_id", s.getLogEntryThread)
	v1.GET("/assets/:id/comments", s.listComments)
	v1.GET("/posts/:pid", s.getPost)
	v1.GET("/posts/:pid/comments", s.listComments)
	v1.GET("/profiles/:handle/posts", s.listProfilePosts)
	v1.GET("/assets/:id/log/photos", s.listAssetLogPhotos)
	v1.GET("/assets/:id/stock", s.listAssetStock)
	v1.GET("/assets/:id/parts-used", s.listAssetPartsUsed)
	v1.GET("/assets/:id/used-in", s.listToolUses)
	v1.GET("/assets/:id/jobs", s.listItemJobs)
	v1.GET("/assets/:id/readings", s.listReadings)
	v1.GET("/assets/:id/checklists", s.listChecklists)
	v1.GET("/job-templates", s.listJobTemplates)
	v1.GET("/workshops/:slug/services", s.listWorkshopServices)
	v1.GET("/services/:sid", s.getWorkshopService)

	authed := v1.Group("", authn.Required())
	authed.GET("/me", s.getMe)
	authed.PATCH("/me", s.updateMe)
	authed.POST("/me/avatar/upload", s.presignAvatar)
	authed.PUT("/me/avatar", s.setAvatar)
	authed.DELETE("/me/avatar", s.deleteAvatar)
	authed.POST("/me/digest", s.sendMyDigest)
	authed.GET("/me/write", s.myWrite)

	authed.GET("/workshops", s.listMyWorkshops)
	authed.POST("/workshops", s.createWorkshop)
	authed.POST("/assets/:id/comments", s.addComment)
	authed.POST("/posts", s.createPost)
	authed.POST("/posts/photos/upload", s.presignPostPhoto)
	authed.POST("/posts/photos", s.processPostPhoto)
	authed.PATCH("/posts/:pid", s.editPost)
	authed.DELETE("/posts/:pid", s.deletePost)
	authed.POST("/posts/:pid/like", s.likePost)
	authed.DELETE("/posts/:pid/like", s.likePost)
	authed.POST("/posts/:pid/report", s.reportPost)
	authed.POST("/posts/:pid/comments", s.addComment)
	authed.POST("/posts/:pid/comments/photos/upload", s.presignCommentPhoto)
	authed.PUT("/posts/:pid/mute", s.muteThread)
	authed.DELETE("/posts/:pid/mute", s.muteThread)
	authed.GET("/me/post-targets", s.listPostTargets)
	authed.POST("/assets/:id/comments/photos/upload", s.presignCommentPhoto)
	authed.POST("/assets/:id/log/:entry_id/like", s.likeEntry)
	// Following items, workshops, models and people (follows.go).
	authed.GET("/follows", s.listFollows)
	authed.PATCH("/follows/:fid", s.updateFollow)
	authed.DELETE("/follows/:fid", s.unfollow)
	authed.POST("/assets/:id/follow", s.followItem)
	authed.POST("/workshops/:slug/follow", s.followWorkshop)
	authed.POST("/profiles/:handle/follow", s.followPerson)
	authed.POST("/models/:brand/:model/follow", s.followModel)
	authed.PUT("/assets/:id/mute", s.muteThread)
	authed.POST("/assets/:id/help", s.askHelp)
	authed.POST("/assets/:id/notes", s.addDraftNote)
	authed.PUT("/assets/:id/draft", s.saveDraftEntry)
	authed.POST("/assets/:id/draft/lines", s.appendDraftLine)
	authed.DELETE("/notes/:nid", s.deleteDraftNote)
	authed.PATCH("/notes/:nid", s.editDraftNote)
	authed.PUT("/assets/:id/draft/order", s.orderDraftNotes)
	authed.DELETE("/drafts/:did", s.discardDraft)
	// Quick logs: started before choosing the item, assigned later.
	authed.POST("/workshops/:slug/quick-logs", s.createQuickLog)
	authed.GET("/workshops/:slug/unfinished", s.listUnfinished)
	authed.GET("/drafts/:did", s.getQuickLog)
	authed.PUT("/drafts/:did", s.saveQuickLog)
	authed.POST("/drafts/:did/photos/upload", s.presignQuickLogPhoto)
	authed.POST("/drafts/:did/notes", s.addQuickLogNote)
	authed.POST("/drafts/:did/assign", s.assignQuickLog)
	// Drawings (Excalidraw): a scene uploaded beside its photo, read back to edit it.
	authed.POST("/assets/:id/log/scenes/upload", s.presignAssetScene)
	authed.POST("/drafts/:did/scenes/upload", s.presignQuickLogScene)
	authed.GET("/notes/:nid/scene", s.noteScene)
	authed.GET("/notes/:nid/image", s.noteImage)
	authed.POST("/assets/:id/log/:entry_id/drawings", s.addEntryDrawing)
	authed.GET("/assets/:id/log/:entry_id/photos/:photo_id/scene", s.entryPhotoScene)
	authed.GET("/assets/:id/log/:entry_id/photos/:photo_id/image", s.entryPhotoImage)
	authed.POST("/photos/:photo_id/redact", s.redactPhoto)
	authed.PATCH("/help/:rid", s.editHelp)
	authed.DELETE("/help/:rid", s.closeHelp)
	authed.DELETE("/assets/:id/mute", s.muteThread)
	authed.DELETE("/assets/:id/log/:entry_id/like", s.likeEntry)
	authed.PATCH("/comments/:cid", s.editComment)
	authed.DELETE("/comments/:cid", s.deleteComment)
	for _, verb := range []string{http.MethodPost, http.MethodDelete} {
		authed.Handle(verb, "/comments/:cid/like", s.likeComment)
		authed.Handle(verb, "/comments/:cid/helped", s.helpedComment)
		authed.Handle(verb, "/comments/:cid/pin", s.pinComment)
		authed.Handle(verb, "/comments/:cid/hide", s.hideComment)
	}
	authed.POST("/comments/:cid/report", s.reportComment)
	// Handles for workshops: a free one for a name, and whether one may be used.
	authed.GET("/workshop-handles", s.suggestWorkshopHandleFor)
	authed.GET("/workshop-handles/:handle", s.checkWorkshopHandle)
	authed.PATCH("/workshops/:slug", s.updateWorkshop)
	authed.DELETE("/workshops/:slug", s.deleteWorkshop)
	authed.POST("/workshops/:slug/transfer", s.transferOwnership)
	authed.POST("/workshops/:slug/logo/upload", s.presignWorkshopLogo)
	authed.PUT("/workshops/:slug/logo", s.setWorkshopLogo)
	authed.DELETE("/workshops/:slug/logo", s.deleteWorkshopLogo)

	authed.POST("/workshops/:slug/assets", s.createAsset)
	authed.PATCH("/assets/:id", s.updateAsset)
	authed.DELETE("/assets/:id", s.deleteAsset)
	authed.PUT("/assets/:id/outcome", s.setOutcome)
	// To another workshop, with its history (handovers.go).
	authed.POST("/assets/:id/move", s.moveAsset)
	authed.GET("/assets/:id/handover", s.getHandover)
	authed.POST("/assets/:id/handover", s.offerHandover)
	authed.DELETE("/assets/:id/handover", s.withdrawHandover)
	authed.GET("/handovers", s.listMyHandovers)
	authed.GET("/handovers/:hid", s.getMyHandover)
	authed.POST("/handovers/:hid/accept", s.acceptHandover)
	authed.POST("/handovers/:hid/decline", s.declineHandover)
	authed.GET("/workshops/:slug/handovers", s.listWorkshopHandovers)
	authed.POST("/assets/:id/stock", s.addStock)
	authed.PATCH("/assets/:id/stock/:movement_id", s.setStockPrice)
	authed.POST("/assets/:id/units", s.addAssetUnit)
	authed.PATCH("/assets/:id/units/:unit_id", s.updateAssetUnit)
	authed.DELETE("/assets/:id/units/:unit_id", s.deleteAssetUnit)
	authed.POST("/assets/:id/units/:unit_id/calibrations", s.addCalibration)
	authed.PATCH("/assets/:id/calibrations/:cid", s.updateCalibration)
	authed.DELETE("/assets/:id/calibrations/:cid", s.deleteCalibration)
	authed.POST("/assets/:id/photos/upload", s.presignAssetPhoto)
	authed.POST("/assets/:id/photos", s.addAssetPhoto)
	authed.PATCH("/assets/:id/photos/:photo_id", s.setAssetPhotoCaption)
	authed.DELETE("/assets/:id/photos/:photo_id", s.deleteAssetPhoto)
	authed.POST("/assets/:id/photos/:photo_id/cover", s.makeAssetPhotoCover)
	authed.PUT("/assets/:id/photos/order", s.setAssetPhotoOrder)
	authed.POST("/assets/:id/log", s.addAssetLogEntry)
	authed.POST("/assets/:id/bom", s.addBOMLines)
	authed.PATCH("/assets/:id/bom/:line_id", s.setBOMQuantity)
	authed.DELETE("/assets/:id/bom/:line_id", s.deleteBOMLine)
	// Jobs inside a repair or project, and what it costs.
	authed.POST("/assets/:id/jobs", s.addItemJob)
	authed.POST("/assets/:id/jobs/template", s.addJobsFromTemplate)
	authed.PUT("/assets/:id/jobs/order", s.setItemJobOrder)
	authed.PATCH("/assets/:id/jobs/:job_id", s.updateItemJob)
	authed.DELETE("/assets/:id/jobs/:job_id", s.deleteItemJob)
	authed.POST("/assets/:id/jobs/:job_id/tasks", s.addJobTasks)
	authed.PUT("/assets/:id/jobs/:job_id/tasks/order", s.setJobTaskOrder)
	authed.PATCH("/assets/:id/jobs/:job_id/tasks/:task_id", s.updateJobTask)
	authed.DELETE("/assets/:id/jobs/:job_id/tasks/:task_id", s.deleteJobTask)
	authed.POST("/assets/:id/costs", s.addItemCost)
	// A vehicle in pieces (vehicle_bags.go, vehicle_sent_out.go, vehicle_originality.go).
	authed.GET("/assets/:id/bags", s.listBags)
	authed.POST("/assets/:id/bags", s.addBag)
	authed.POST("/assets/:id/bags/state", s.setBagState)
	authed.POST("/assets/:id/bags/move", s.moveBags)
	authed.POST("/assets/:id/bags/photos/upload", s.presignBagPhoto)
	authed.GET("/assets/:id/bags/:bag_id", s.getBag)
	authed.GET("/assets/:id/bags/numbered/:number", s.getBagNumbered)
	authed.PUT("/assets/:id/bags/:bag_id", s.updateBag)
	authed.DELETE("/assets/:id/bags/:bag_id", s.deleteBag)
	authed.POST("/assets/:id/bags/:bag_id/photos", s.addBagPhoto)
	authed.DELETE("/assets/:id/bags/:bag_id/photos/:photo_id", s.deleteBagPhoto)
	authed.POST("/assets/:id/sent-out", s.addSentOut)
	authed.PUT("/assets/:id/sent-out/:sid", s.updateSentOut)
	authed.POST("/assets/:id/sent-out/:sid/back", s.sentOutBack)
	authed.DELETE("/assets/:id/sent-out/:sid", s.deleteSentOut)
	authed.PUT("/assets/:id/part-of", s.setPartOf)
	authed.DELETE("/assets/:id/pieces/:piece_id", s.removePiece)
	authed.POST("/assets/:id/originality", s.addOriginality)
	authed.PUT("/assets/:id/originality/:oid", s.updateOriginality)
	authed.DELETE("/assets/:id/originality/:oid", s.deleteOriginality)
	authed.PUT("/assets/:id/costs/:cost_id", s.updateItemCost)
	authed.DELETE("/assets/:id/costs/:cost_id", s.deleteItemCost)
	// What was measured (also on tools), and what was gone through and checked.
	authed.GET("/assets/:id/readings/start", s.readingStarts)
	authed.POST("/assets/:id/readings", s.addReadings)
	authed.PUT("/assets/:id/readings/:sheet_id", s.updateReadings)
	authed.DELETE("/assets/:id/readings/:sheet_id", s.deleteReadings)
	authed.GET("/assets/:id/checklists/start", s.checklistStarts)
	authed.POST("/assets/:id/checklists", s.addChecklist)
	authed.PUT("/assets/:id/checklists/:list_id", s.updateChecklist)
	authed.DELETE("/assets/:id/checklists/:list_id", s.deleteChecklist)
	authed.PATCH("/assets/:id/checklists/:list_id/items/:item_id", s.updateCheckItem)
	authed.POST("/assets/:id/checklists/:list_id/finish", s.finishChecklist)
	authed.PUT("/assets/:id/budget", s.setItemBudget)
	authed.GET("/workshops/:slug/shopping", s.shoppingList)
	authed.GET("/workshops/:slug/receipts", s.listReceipts)
	authed.POST("/workshops/:slug/receipts", s.addReceipt)
	authed.GET("/workshops/:slug/receipts/:rid", s.getReceipt)
	authed.GET("/workshops/:slug/receipts/:rid/pdf", s.receiptPDF)
	authed.PUT("/workshops/:slug/receipts/:rid", s.updateReceipt)
	authed.DELETE("/workshops/:slug/receipts/:rid", s.deleteReceipt)
	authed.GET("/assets/:id/invoice-draft", s.invoiceDraft)
	authed.GET("/workshops/:slug/invoices", s.listInvoices)
	authed.POST("/workshops/:slug/invoices", s.addInvoice)
	authed.GET("/workshops/:slug/invoices/:iid", s.getInvoice)
	authed.GET("/workshops/:slug/invoices/:iid/pdf", s.invoicePDF)
	authed.PUT("/workshops/:slug/invoices/:iid", s.updateInvoice)
	authed.PUT("/workshops/:slug/invoices/:iid/paid", s.setInvoicePaid)
	authed.DELETE("/workshops/:slug/invoices/:iid", s.deleteInvoice)
	authed.GET("/assets/:id/estimate-draft", s.estimateDraft)
	// Its whole history as a PDF or a ZIP (its people).
	authed.GET("/assets/:id/export", s.exportItem)
	authed.GET("/workshops/:slug/estimates", s.listEstimates)
	authed.POST("/workshops/:slug/estimates", s.addEstimate)
	authed.GET("/workshops/:slug/estimates/:eid", s.getEstimate)
	authed.GET("/workshops/:slug/estimates/:eid/pdf", s.estimatePDF)
	authed.PUT("/workshops/:slug/estimates/:eid", s.updateEstimate)
	authed.PUT("/workshops/:slug/estimates/:eid/status", s.setEstimateStatus)
	authed.DELETE("/workshops/:slug/estimates/:eid", s.deleteEstimate)
	authed.POST("/workshops/:slug/receipt-files/upload", s.presignReceiptFile)
	authed.POST("/workshops/:slug/receipts/:rid/files", s.addReceiptFile)
	authed.DELETE("/workshops/:slug/receipts/:rid/files/:file_id", s.removeReceiptFile)
	authed.POST("/assets/:id/log/photos/upload", s.presignLogPhoto)
	authed.DELETE("/assets/:id/log/:entry_id/photos/:photo_id", s.deleteLogPhoto)
	authed.POST("/assets/:id/log/attachments/upload", s.presignLogAttachment)
	authed.DELETE("/assets/:id/log/:entry_id/attachments/:attachment_id", s.deleteLogAttachment)
	authed.POST("/assets/:id/documents/upload", s.presignAssetDocument)
	authed.POST("/assets/:id/documents", s.addAssetDocument)
	authed.PATCH("/assets/:id/documents/:doc_id", s.showAssetDocument)
	authed.DELETE("/assets/:id/documents/:doc_id", s.deleteAssetDocument)
	authed.PATCH("/assets/:id/log/:entry_id", s.updateAssetLogEntry)
	authed.DELETE("/assets/:id/log/:entry_id", s.deleteAssetLogEntry)

	authed.GET("/workshops/:slug/members", s.listMembers)
	authed.PATCH("/workshops/:slug/members/:user_id", s.changeMemberRole)
	authed.DELETE("/workshops/:slug/members/:user_id", s.removeMember)

	authed.GET("/workshops/:slug/invitations", s.listWorkshopInvitations)
	authed.POST("/workshops/:slug/invitations", s.inviteMember)
	authed.DELETE("/workshops/:slug/invitations/:id", s.revokeInvitation)

	authed.GET("/invitations", s.listMyInvitations)
	authed.POST("/invitations/:id/accept", s.respondToInvitation(true))
	authed.POST("/invitations/:id/decline", s.respondToInvitation(false))

	authed.POST("/workshops/:slug/services", s.createWorkshopService)
	authed.PATCH("/services/:sid", s.updateWorkshopService)
	authed.DELETE("/services/:sid", s.deleteWorkshopService)
	authed.POST("/services/:sid/move", s.moveWorkshopService)

	authed.GET("/conversations", s.listConversations)
	authed.POST("/conversations", s.startConversation)
	authed.GET("/conversations/:cid", s.getConversation)
	authed.POST("/conversations/:cid/messages", s.replyInConversation)
	authed.PUT("/conversations/:cid/block", s.blockInConversation)
	authed.DELETE("/conversations/:cid/block", s.blockInConversation)
	authed.PUT("/conversations/:cid/hide", s.hideConversation)
	authed.POST("/messages/:mid/report", s.reportMessage)

	authed.GET("/notifications", s.listNotifications)
	authed.GET("/notifications/count", s.countNotifications)
	authed.POST("/notifications/bulk", s.bulkNotifications)
	authed.POST("/notifications/read-all", s.readAllNotifications)
	authed.GET("/notification-settings", s.listNotificationSettings)
	authed.PUT("/notification-settings", s.updateNotificationSettings)

	return r
}

func (s *Server) healthz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// maxRequestBody caps what a request may send. Every body here is a small
// JSON document; files go straight to the object store with presigned URLs.
const maxRequestBody = 1 << 20 // 1 MiB

// limitBody stops a client from making the API read an unbounded body into
// memory: reading past the limit fails, and binding answers 400.
func limitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > n {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{"error": "too_large", "message": "The request is too large."})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}

// refuseNUL answers 400 when the path or query string contains a NUL
// character. PostgreSQL cannot store NUL in text, so such a value would only
// end as a database error (500); it is never valid input here.
func refuseNUL() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.ContainsRune(c.Request.URL.Path, 0) || strings.Contains(c.Request.URL.RawQuery, "%00") ||
			strings.ContainsRune(c.Request.URL.RawQuery, 0) {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "message": "The address contains characters that are not allowed."})
			return
		}
		c.Next()
	}
}
