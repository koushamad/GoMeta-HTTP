# GoMeta-HTTP Documentation

Welcome to the GoMeta-HTTP documentation! This directory contains comprehensive documentation for understanding, using, and developing with GoMeta-HTTP.

## Documentation Structure

### 📐 [Architecture](./architecture/)
System architecture, design patterns, and technical specifications.
- Module system design
- Plugin architecture
- Core framework
- Data flow and pipelines

### 👨‍💻 [Development](./development/)
Guides for developers working on or extending GoMeta-HTTP.
- Getting started with development
- Module development guide
- Plugin development guide
- Testing guide
- Contributing guidelines

### 🔌 [API Reference](./api/)
Detailed API documentation for all public interfaces.
- Core API
- Module API
- Plugin API
- Context and EventBus APIs

### 📚 [User Guides](./guides/)
End-user documentation for using GoMeta-HTTP.
- Quickstart guide
- User guide
- Examples and tutorials
- Troubleshooting

### 📊 Observability & Monitoring
Production-ready observability system with metrics, tracing, and dashboards.
- [OBSERVABILITY.md](./OBSERVABILITY.md) - Complete observability guide (main hub)
- [OBSERVABILITY_QUICK_START.md](./OBSERVABILITY_QUICK_START.md) - 5-minute setup
- [PROMETHEUS_SETUP.md](./PROMETHEUS_SETUP.md) - Prometheus integration guide
- [GRAFANA_DASHBOARDS.md](./GRAFANA_DASHBOARDS.md) - Dashboard setup and templates
- [OBSERVABILITY_TROUBLESHOOTING.md](./OBSERVABILITY_TROUBLESHOOTING.md) - Common issues and solutions
- [MODULE_METRICS.md](./MODULE_METRICS.md) - Module metrics reference
- [TRACING_INTEGRATION_GUIDE.md](./TRACING_INTEGRATION_GUIDE.md) - Distributed tracing
- [PERFORMANCE_TRACING.md](./PERFORMANCE_TRACING.md) - Performance tracking
- [OBSERVABILITY_AND_ERROR_HANDLING.md](./OBSERVABILITY_AND_ERROR_HANDLING.md) - Error integration

### 🔄 [Refactoring](./refactoring/)
Phase 0 refactoring analysis and planning documentation.
- REDESIGN_AUDIT.md - Comprehensive codebase analysis
- Architecture visualizations
- Technical debt analysis
- Refactoring roadmap

## Quick Links

**For Users:**
- [Quickstart Guide](./guides/quickstart.md)
- [User Guide](./guides/user-guide.md)
- [Examples](./guides/examples.md)

**For Developers:**
- [Getting Started](./development/getting-started.md)
- [Module Development](./development/module-development.md)
- [Testing Guide](./development/testing-guide.md)

**For Contributors:**
- [Contributing Guidelines](./development/contributing.md)
- [Architecture Overview](./architecture/00-overview.md)

**For Observability:**
- [5-Minute Quick Start](./OBSERVABILITY_QUICK_START.md) - Get started fast
- [Complete Guide](./OBSERVABILITY.md) - Full documentation
- [Prometheus Setup](./PROMETHEUS_SETUP.md) - Monitoring integration
- [Grafana Dashboards](./GRAFANA_DASHBOARDS.md) - Visualization
- [Troubleshooting](./OBSERVABILITY_TROUBLESHOOTING.md) - Common issues

**For Refactoring:**
- [REDESIGN_AUDIT.md](./refactoring/REDESIGN_AUDIT.md) - Comprehensive Phase 0 analysis
- [Dependency Visualizations](./refactoring/visualizations/)

## Current Documentation (Legacy)

The following documentation files are in the process of being reorganized:
- `CIRCULAR_DEPENDENCY_DETECTION.md`
- `E2E_TESTING_DOCUMENTATION.md`
- `ERROR_RECOVERY_GUIDE.md`
- `MODULE_PRIORITY_SYSTEM.md`
- `PIPELINE_STAGES.md`
- `PLUGIN_SECURITY.md`
- `PRIORITY_SYSTEM_USER_GUIDE.md`

These will be migrated to the appropriate subdirectories as part of Task 0.1.10.

## Contributing to Documentation

Documentation improvements are always welcome! Please see [Contributing Guidelines](./development/contributing.md) for how to contribute.

## Documentation Standards

- Use clear, concise language
- Include code examples where applicable
- Keep documentation up-to-date with code changes
- Use proper markdown formatting
- Include table of contents for long documents

---

*Last Updated: November 10, 2025 | Phase 3: Observability Documentation*
