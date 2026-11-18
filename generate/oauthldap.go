package generate

import (
	"github.com/semay-cli/sql-crud/stemplates"
)

// GenerateAuthProviders emits the pluggable LDAP/OAuth auth-provider code
// (repository/auth_providers.go, auth_ldap.go, auth_oauth.go) for the SSO
// auth app. Only meaningful when the current app is the auth app - callers
// invoke it right after GenerateSSOLogin/GenerateSSOLoginFiber, which are
// themselves gated the same way.
func GenerateAuthProviders(data stemplates.ProjectSetting) {
	tmplBase := stemplates.LoadTemplate("authProviders")
	tmplLDAP := stemplates.LoadTemplate("ldapProvider")
	tmplOAuth := stemplates.LoadTemplate("oauthProvider")

	stemplates.WriteTemplateToFileSetting("repository/auth_providers.go", tmplBase, data)
	stemplates.WriteTemplateToFileSetting("repository/auth_ldap.go", tmplLDAP, data)
	stemplates.WriteTemplateToFileSetting("repository/auth_oauth.go", tmplOAuth, data)
}
