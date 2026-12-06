package cronjob

import (
	"github.com/shenaba/2s-ui/database"
	"github.com/shenaba/2s-ui/logger"
	"github.com/shenaba/2s-ui/service"
)

type DepleteJob struct {
	service.ClientService
	service.InboundService
	service.NodeSyncService
}

func NewDepleteJob() *DepleteJob {
	return new(DepleteJob)
}

func (s *DepleteJob) Run() {
	var enableChanged []string
	var err error
	var restart bool
	// Held so that a restart cannot fall between the two: one that read its
	// config before the commit would come up with the depleted clients still
	// enabled, and the hot update below would have skipped the core.
	service.HoldCore(func() {
		// Inbounds over their own cap (#289) first, so the client pass below
		// does not rebuild one that is about to go.
		if _, inbErr := s.InboundService.DepleteInbounds(); inbErr != nil {
			logger.Warning("Disable depleted inbounds failed: ", inbErr)
		}
		var inboundIds []uint
		var endpointIDs []uint
		inboundIds, enableChanged, err = s.ClientService.DepleteClients(&endpointIDs)
		if err != nil {
			return
		}
		// UpdateInboundsUsers already filters to node_id IS NULL — only local
		// inbounds are touched here.
		var updateErr error
		restart, updateErr = (&service.ConfigService{}).UpdateClientAccess(database.GetDB(), inboundIds, endpointIDs)
		if updateErr != nil {
			logger.Error("unable to update client access: ", updateErr)
			restart = true
		}
	})
	if err != nil {
		logger.Warning("Disable depleted users failed: ", err)
		return
	}
	if restart {
		if err := (&service.ConfigService{}).RestartCore(); err != nil {
			logger.Error("unable to refresh client access: ", err)
		}
	}
	// Fan the new enable state out to nodes: reconcile sees it in the expected
	// set and pushes an edit; the node then hot-restarts and drops (or readmits)
	// connections. Both directions have to go — a round that only re-enabled
	// auto-reset clients still leaves the nodes rejecting paid-up users until
	// the hourly safety net.
	if len(enableChanged) > 0 {
		s.NodeSyncService.MarkAllDirty()
		go s.NodeSyncService.ReconcileDirtyOnline()
	}
}
