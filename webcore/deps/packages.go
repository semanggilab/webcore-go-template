package deps

import (
	dummy "github.com/semanggilab/webcorego-template-mod"
	"github.com/webcore-go/webcore/app/core"
)

var APP_PACKAGES = []core.Module{
	dummy.NewModule(),

	// Add your packages here
}
