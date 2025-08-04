package permission

import (
	"fmt"
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

var enforcer *casbin.Enforcer

func Init(db *gorm.DB) {

	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize gorm adapter: %s", err))
	}
	fromString, err := model.NewModelFromString(`[request_definition]
		r = sub, obj, act
		
		[policy_definition]
		p = sub, obj, act
		
		[role_definition]
		g = _, _
		
		[policy_effect]
		e = some(where (p.eft == allow))
		
		[matchers]
		m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act`)
	if err != nil {
		return
	}

	enforcer, err = casbin.NewEnforcer(fromString, adapter)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize casbin: %s", err))
	}
	err = enforcer.LoadPolicy()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize casbin: %s", err))
	}

}
