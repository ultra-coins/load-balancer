package store

import (
	"errors"

	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

// RouteStore is a route.Repository on gorm. Get one from Store.Routes.
type RouteStore struct {
	db *gorm.DB
}

func (r *RouteStore) Create(userID user.ID, domainID domain.ID, groupID target.GroupID) (*route.Route, error) {
	rt := route.Route{UserID: userID, DomainID: domainID, TargetGroupID: groupID}
	err := r.db.Create(&rt).Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, route.ErrDuplicate
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return nil, route.ErrNotFound
	case err != nil:
		return nil, err
	}
	return &rt, nil
}

func (r *RouteStore) ListSites() ([]route.Site, error) {
	var routes []route.Route
	if err := r.db.Order("created_at, id").Find(&routes).Error; err != nil {
		return nil, err
	}
	if len(routes) == 0 {
		return nil, nil
	}
	domainIDs := make([]domain.ID, 0, len(routes))
	groupIDs := make([]target.GroupID, 0, len(routes))
	for _, rt := range routes {
		domainIDs = append(domainIDs, rt.DomainID)
		groupIDs = append(groupIDs, rt.TargetGroupID)
	}

	var domains []domain.Domain
	if err := r.db.Where("id IN ?", domainIDs).Find(&domains).Error; err != nil {
		return nil, err
	}
	var groups []target.Group
	if err := r.db.Where("id IN ?", groupIDs).Find(&groups).Error; err != nil {
		return nil, err
	}
	var targets []target.Target
	if err := r.db.Where("target_group_id IN ?", groupIDs).Order("ip, port").Find(&targets).Error; err != nil {
		return nil, err
	}

	domainByID := make(map[domain.ID]domain.Domain, len(domains))
	for _, d := range domains {
		domainByID[d.ID] = d
	}
	targetsByGroup := make(map[target.GroupID][]target.Target, len(groups))
	for _, t := range targets {
		targetsByGroup[t.TargetGroupID] = append(targetsByGroup[t.TargetGroupID], t)
	}
	destinationByGroup := make(map[target.GroupID]route.Destination, len(groups))
	for _, g := range groups {
		destinationByGroup[g.ID] = route.Destination{Group: g, Targets: targetsByGroup[g.ID]}
	}

	var sites []route.Site
	siteIndex := make(map[domain.ID]int, len(domains))
	for _, rt := range routes {
		i, ok := siteIndex[rt.DomainID]
		if !ok {
			i = len(sites)
			siteIndex[rt.DomainID] = i
			sites = append(sites, route.Site{Domain: domainByID[rt.DomainID]})
		}
		sites[i].Destinations = append(sites[i].Destinations, destinationByGroup[rt.TargetGroupID])
	}
	return sites, nil
}
