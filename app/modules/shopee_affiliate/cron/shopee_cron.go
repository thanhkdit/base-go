package cron

import (
	"log"
	"time"
	"go-base-api/app/modules/shopee_affiliate/services"
)

// StartShopeeCron starts the background cron tasks for syncing Shopee conversions.
func StartShopeeCron() {
	shopeeService := services.NewShopeeAffiliateService()

	// Daily Sync: runs once every day at 17:00 (5:00 PM) Vietnam Time (GMT+7)
	go func() {
		// Define Vietnam timezone (ICT = GMT+7)
		ictZone := time.FixedZone("ICT", 7*60*60)

		for {
			now := time.Now().In(ictZone)
			// Calculate next run at 17:00 (5:00 PM) ICT
			nextRun := time.Date(now.Year(), now.Month(), now.Day(), 17, 0, 0, 0, ictZone)
			if now.After(nextRun) {
				nextRun = nextRun.AddDate(0, 0, 1)
			}
			duration := time.Until(nextRun)
			log.Printf("[Shopee Cron] Next daily sync (2 days back) scheduled in %v at %v (Vietnam Time)\n", duration, nextRun)
			time.Sleep(duration)

			log.Println("[Shopee Cron] Executing daily sync (2 days back) at 17:00 Vietnam Time...")
			nowICT := time.Now().In(ictZone)
			
			// Fetch from 2 days ago until current time today (since we query both purchase and complete time, 2 days is enough)
			start := time.Date(nowICT.Year(), nowICT.Month(), nowICT.Day(), 0, 0, 0, 0, ictZone).AddDate(0, 0, -2)
			end := nowICT

			_, err := shopeeService.SyncConversions(start, end)
			if err != nil {
				log.Printf("[Shopee Cron] Daily sync failed: %v\n", err)
			}
		}
	}()
}
