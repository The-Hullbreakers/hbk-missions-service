package composition

import (
	"log"
	"time"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// startSeasonScheduler builds the season scheduler — optional outbox
// drain when a domain-events publisher is configured — and starts its
// tick loop against the configured shutdown context.
func startSeasonScheduler(cfg Config, seasonStore *missiondynamo.SeasonStore,
	freezeApp *application.FreezeSeasonHandler, finalizeApp *application.SeasonFinalizer,
	createScheduledSeasonApp *application.CreateScheduledSeasonHandler,
	adjudicationLock *missiondynamo.AdjudicationLock) {
	var outbox application.PendingIntentDrainer
	if cfg.DomainEvents != nil {
		outbox = application.NewPlacementFactPublisher(seasonStore, seasonStore, cfg.DomainEvents, seasonStore, seasonStore)
	}
	scheduler := application.NewSeasonScheduler(seasonStore, application.NewRealClock(), freezeApp, finalizeApp, createScheduledSeasonApp, outbox)
	scheduler.WithOrphanSweep(adjudicationLock, orphanLogReporter{}, 24*time.Hour)
	scheduler.Start(cfg.ShutdownContext, cfg.SchedulerTick, func(err error) {
		log.Printf("season scheduler tick failed: %v", err)
	})
}

// evidenceDeleteFailure reports a post-commit evidence blob delete failure:
// storage hygiene, never a business outcome.
func evidenceDeleteFailure(err error) {
	log.Printf("evidence object delete failed: %v", err)
}
