package handler

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/content-services/content-sources-backend/pkg/api"
	"github.com/content-services/content-sources-backend/pkg/clients/feature_service_client"
	"github.com/content-services/content-sources-backend/pkg/clients/terms_service_client"
	"github.com/content-services/content-sources-backend/pkg/dao"
	"github.com/content-services/content-sources-backend/pkg/rbac"
	"github.com/content-services/content-sources-backend/pkg/tasks/client"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentSourcesLightwellRouteRules(t *testing.T) {
	group := echo.New().Group(api.FullRootPath())
	daoReg := &dao.DaoRegistry{}
	var fsClient feature_service_client.FeatureServiceClient
	var tsClient terms_service_client.TermsServiceClient
	var taskClient client.TaskClient

	RegisterLightwellPackageRoutes(group, daoReg, nil, nil, &fsClient)
	RegisterLightwellAdvisoryRoutes(group, daoReg, &fsClient)
	RegisterLightwellTermsRoutes(group, &tsClient, &fsClient)
	RegisterLightwellVulnerabilityRoutes(group, daoReg)
	RegisterCoverageReportRoutes(group, daoReg, &taskClient, nil, &fsClient)
	RegisterPackageRoutes(group, daoReg, nil, nil, nil)

	tests := []struct {
		method string
		path   string
		rule   rbac.LightwellRule
	}{
		{http.MethodGet, "/lightwell/packages", rbac.LightwellPackagesAny},
		{http.MethodGet, "/lightwell/package_versions", rbac.LightwellPackagesAny},
		{http.MethodGet, "/lightwell/advisories", rbac.LightwellPackagesAny},
		{http.MethodGet, "/lightwell/terms/required", rbac.LightwellAny},
		{http.MethodGet, "/lightwell/beacon/status/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/lightwell/beacon/vulnerabilities/customers/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/lightwell/beacon/vulnerabilities/ltwlsupt-ticket-ids/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/lightwell/beacon/vulnerabilities/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/lightwell/beacon/packages/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/lightwell/beacon/packages/vulnerabilities/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/lightwell/beacon/global_statistics/", rbac.LightwellSubmissionRead},
		{http.MethodGet, "/repositories/:uuid/packages", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/java_packages/:group/:name", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/java_packages/:group/:name/:version", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/java_packages/:group/:name/:version/files", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/java_packages/:group/:name/:version/files/:filename", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/python_packages/:name/:version", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/python_packages/:name/:version/files", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/python_packages/:name/:version/files/:filename", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/python_packages/:name", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/javascript_packages/:scope/:name/:version", rbac.LightwellPackagesAny},
		{http.MethodGet, "/repositories/:uuid/javascript_packages/:scope/:name", rbac.LightwellPackagesAny},
		{http.MethodPost, "/coverage_reports/", rbac.LightwellLens},
		{http.MethodGet, "/coverage_reports/:uuid", rbac.LightwellLens},
		{http.MethodGet, "/coverage_reports/:uuid/packages", rbac.LightwellLens},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rule, ok := rbac.LightwellPermissions.Rule(rbac.NamespaceContentSources, tt.method, tt.path)
			require.True(t, ok, "route has no lightwell rule")
			assert.Equal(t, reflect.ValueOf(tt.rule).Pointer(), reflect.ValueOf(rule).Pointer())
		})
	}

	_, ok := rbac.LightwellPermissions.Rule(rbac.NamespaceContentSources, http.MethodGet, "/repositories/")
	assert.False(t, ok, "the generic repositories endpoint only accepts the legacy permission")
}
