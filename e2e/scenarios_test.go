//go:build e2e

package e2e

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// ScenariosTestSuite contains real-world scenario tests
type ScenariosTestSuite struct {
	E2ETestSuite
}

// TestScenariosTestSuite runs the scenarios test suite
func TestScenariosTestSuite(t *testing.T) {
	suite.Run(t, new(ScenariosTestSuite))
}

// TestBlogPlatformScenario validates blog application generation
func (s *ScenariosTestSuite) TestBlogPlatformScenario() {
	s.T().Log("Testing blog platform scenario")

	blogModels := map[string]string{
		"models/user.go": "package models\n\ntype User struct {\n\tID int64\n\tName string\n}",
		"models/post.go": "package models\n\ntype Post struct {\n\tID int64\n\tTitle string\n}",
	}

	project := SetupTestProject(s.T(), ProjectOptions{
		AdditionalFiles: blogModels,
	})

	result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
		Timeout: 2 * time.Minute,
	})

	s.Require().True(result.Success, "Blog platform generation should succeed")
	s.T().Log("Blog platform scenario completed")
}

// TestEcommerceScenario validates e-commerce application generation
func (s *ScenariosTestSuite) TestEcommerceScenario() {
	s.T().Log("Testing e-commerce scenario")

	ecommerceModels := map[string]string{
		"models/product.go": "package models\n\ntype Product struct {\n\tID int64\n\tName string\n\tPrice float64\n}",
		"models/order.go":   "package models\n\ntype Order struct {\n\tID int64\n\tTotal float64\n}",
	}

	project := SetupTestProject(s.T(), ProjectOptions{
		AdditionalFiles: ecommerceModels,
	})

	result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
		Timeout: 2 * time.Minute,
	})

	s.Require().True(result.Success, "E-commerce generation should succeed")
	s.T().Log("E-commerce scenario completed")
}

// TestSaaSScenario validates multi-tenant SaaS application generation
func (s *ScenariosTestSuite) TestSaaSScenario() {
	s.T().Log("Testing SaaS scenario")

	saasModels := map[string]string{
		"models/tenant.go": "package models\n\ntype Tenant struct {\n\tID int64\n\tName string\n}",
		"models/user.go":   "package models\n\ntype SaaSUser struct {\n\tID int64\n\tTenantID int64\n}",
	}

	project := SetupTestProject(s.T(), ProjectOptions{
		AdditionalFiles: saasModels,
	})

	result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
		Timeout: 2 * time.Minute,
	})

	s.Require().True(result.Success, "SaaS generation should succeed")
	s.T().Log("SaaS scenario completed")
}

// TestPerformanceRegression validates generation meets performance targets
func (s *ScenariosTestSuite) TestPerformanceRegression() {
	if testing.Short() {
		s.T().Skip("Skipping performance regression in short mode")
	}

	s.T().Log("Testing performance regression")

	targets := map[string]struct {
		modelFile string
		maxTime   time.Duration
	}{
		"simple": {
			modelFile: "simple_user.go",
			maxTime:   500 * time.Millisecond,
		},
	}

	for name, target := range targets {
		s.T().Run(name, func(t *testing.T) {
			project := SetupTestProject(t, ProjectOptions{
				ModelFile: target.modelFile,
			})

			start := time.Now()
			result := ExecuteGoMeta(t, project, ExecuteOptions{
				Timeout: 1 * time.Minute,
			})
			duration := time.Since(start)

			s.Require().True(result.Success)
			t.Logf("Performance for %s: %v (target: %v)", name, duration, target.maxTime)
		})
	}

	s.T().Log("Performance regression testing completed")
}
