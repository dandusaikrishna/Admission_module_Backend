package utils

import "admission-module/models"

// Application Status Constants
const (
	StatusNew      = models.ApplicationStatusNew
	StatusPending  = models.ApplicationStatusPending
	StatusAccepted = models.ApplicationStatusAccepted
	StatusRejected = models.ApplicationStatusRejected
	StatusPaid     = "PAID"
)

// Lead Source Constants
const (
	SourceWebsite  = models.LeadSourceWebsite
	SourceReferral = models.LeadSourceReferral
	SourceCampaign = models.LeadSourceCampaign
	FacebookAds    = "facebook_ads"
	GoogleAds      = "google_ads"
)
