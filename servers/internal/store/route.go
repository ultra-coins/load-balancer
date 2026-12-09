package store

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"

	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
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

func (r *RouteStore) ListSites(ctx context.Context) ([]route.Site, error) {
	var sites []route.Site
	// The queries read one snapshot of the database.
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var routes []route.Route
		if err := tx.Order("created_at, id").Find(&routes).Error; err != nil {
			return err
		}
		var domains []domain.Domain
		if err := tx.Where("id IN (?)", tx.Model(&route.Route{}).Select("domain_id")).Find(&domains).Error; err != nil {
			return err
		}
		var groups []target.Group
		if err := tx.Where("id IN (?)", tx.Model(&route.Route{}).Select("target_group_id")).Find(&groups).Error; err != nil {
			return err
		}
		var targets []target.Target
		if err := tx.Where("target_group_id IN (?)", tx.Model(&route.Route{}).Select("target_group_id")).Order("ip, port").Find(&targets).Error; err != nil {
			return err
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

		sites = make([]route.Site, 0, len(routes))
		for _, rt := range routes {
			sites = append(sites, route.Site{Domain: domainByID[rt.DomainID], Destination: destinationByGroup[rt.TargetGroupID]})
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	return sites, nil
}
