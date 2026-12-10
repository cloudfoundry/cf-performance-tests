package audit_events

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/cloudfoundry/cf-test-helpers/v2/workflowhelpers"
	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"

	"github.com/cloudfoundry/cf-performance-tests/helpers"
)

var testConfig = helpers.NewConfig()
var testSetup *workflowhelpers.ReproducibleTestSuiteSetup
var ccdb *sql.DB
var uaadb *sql.DB
var ctx context.Context

// newest seeded event is just before seedEnd; the test window is the last 24h before it
var seedEnd time.Time

const test_version = "v2"

const (
	// main test parameters:
	numEvents       = 3000000
	numDays         = 28 // stays below the default events cleanup cutoff (31 days)
	targetEventType = "audit.app.update"
	targetEvery     = 20 // every 20th event has targetEventType (5%)
)

var _ = BeforeSuite(func() {
	testSetup = workflowhelpers.NewTestSuiteSetup(&testConfig)
	testSetup.Setup()
	ccdb, uaadb, ctx = helpers.OpenDbConnections(testConfig)
	helpers.ImportStoredProcedures(ccdb, ctx, testConfig)

	// ids grow with created_at like in production, so the newest events have the highest ids
	seedEnd = time.Now().UTC().Truncate(time.Second)
	createEventsStatement := fmt.Sprintf("create_events_chronological('%s', %d, %d, %d, '%s')",
		targetEventType, targetEvery, numEvents, numDays, seedEnd.Format("2006-01-02 15:04:05"))
	helpers.ExecuteStoredProcedure(ccdb, ctx, createEventsStatement, testConfig)

	helpers.AnalyzeDB(ccdb, ctx, testConfig)

	// VACUUM FULL in AnalyzeDB leaves the visibility map empty, so index-only scans would depend on
	// autovacuum timing; a plain VACUUM fills it deterministically before measuring
	if testConfig.DatabaseType == helpers.PsqlDb {
		helpers.ExecuteStatement(ccdb, ctx, "VACUUM (ANALYZE) events;")
	}
})

var _ = AfterSuite(func() {
	helpers.CleanupTestData(ccdb, uaadb, ctx, testConfig)

	err := ccdb.Close()
	if err != nil {
		log.Print(err)
	}

	if uaadb != nil {
		err = uaadb.Close()
		if err != nil {
			log.Print(err)
		}
	}
})

var _ = ReportAfterSuite("Audit events test suite", func(report types.Report) {
	helpers.GenerateReports(helpers.ConfigureJsonReporter(&testConfig, "audit-events", "audit events", test_version), report)
})

func TestAuditEvents(t *testing.T) {
	helpers.LoadConfig(&testConfig)
	RegisterFailHandler(Fail)
	RunSpecs(t, "AuditEventsTest Suite")
}
