     STDIN
   1 # GoMeta-HTTP Refactoring Quick Reference
   2 
   3 ## Files to Refactor (Sorted by Priority)
   4 
   5 ### Critical Priority (Largest Impact, Start Here)
   6 
   7 | File | Current Lines | Target | Issue | Effort |
   8 |------|---------------|--------|-------|--------|
   9 | modules/scaffold/scaffold.go | 1,241 | 200-400 | Single file doing 7 things | HIGH |
  10 | modules/template/builtin.go | 803 | 100-150 | All template constants in one file | MEDIUM |
  11 | cmd/make.go | 673 | 300-400 | CLI command too large, uses fmt.Print | MEDIUM |
  12 | modules/generator/generator.go | 597 | 200-250 | 4 concerns combined | MEDIUM |
  13 | modules/plugin/manager.go | 502 | 200-250 | 8 responsibilities, complex | MEDIUM |
  14 
  15 ### High Priority (Code Quality)
  16 
  17 | Issue | Files Affected | Fix | Effort |
  18 |-------|----------------|-----|--------|
  19 | Logger duplication | scaffold.go, plugin/manager.go | Create core/logger_adapters.go | LOW |
  20 | CLI logging | cmd/make.go, cmd/reviewer/*.go | Replace fmt.Print with slog | LOW |
  21 | Config patterns | 5 modules | Create BaseModuleConfig | MEDIUM |
  22 | Error handling | All modules | Establish guidelines, audit | MEDIUM |
  23 
  24 ### Medium Priority (Architecture)
  25 
  26 | Issue | Files Affected | Fix | Effort |
  27 |-------|----------------|-----|--------|
  28 | Context patterns | 68+ occurrences | Create context_helpers.go | MEDIUM |
  29 | Validation patterns | 4+ modules | Enhance validators.go | LOW |
  30 | Module complexity | plugin, generator | Decompose into sub-components | MEDIUM |
  31 
  32 ---
  33 
  34 ## Quick Reference Checklists
  35 
  36 ### Before Starting Refactoring
  37 
  38 - [ ] Review REFACTORING_ANALYSIS.md (933 lines, comprehensive)
  39 - [ ] Ensure tests pass: `go test ./...`
  40 - [ ] Check coverage: `go test -coverprofile=coverage.out ./...`
  41 - [ ] Create feature branch: `git checkout -b refactor/module-name`
  42 
  43 ### Scaffold Module Refactoring (1,241 lines)
  44 
  45 **Step 1: Create Structure**
  46 - [ ] Create modules/scaffold/templates/ directory
  47 - [ ] Create modules/scaffold/generators/ directory  
  48 - [ ] Create modules/scaffold/config.go
  49 
  50 **Step 2: Extract Generators** (27 methods → individual files)
  51 - [ ] Extract generateGoMod() → generators/gomod_generator.go
  52 - [ ] Extract generateGoMetaYAML() → generators/config_generator.go
  53 - [ ] Extract generateLogger() → generators/logger_generator.go
  54 - [ ] Extract generateDatabase() → generators/database_generator.go
  55 - [ ] Extract generateREADME() → generators/docs_generator.go (with quickstart)
  56 - [ ] Extract generateMainGo() → generators/main_generator.go (if needed)
  57 
  58 **Step 3: Update Main File**
  59 - [ ] Keep only InitProject() and core orchestration
  60 - [ ] Update to delegate to generators
  61 - [ ] Reduce to ~200 lines
  62 
  63 **Step 4: Test**
  64 - [ ] Run unit tests for each generator
  65 - [ ] Run integration tests
  66 - [ ] Verify coverage maintained
  67 
  68 ### Template Module Refactoring (803 lines)
  69 
  70 **Step 1: Extract Templates**
  71 - [ ] Create modules/template/templates/ directory
  72 - [ ] Move crudHandlerTemplate → templates/handler.go
  73 - [ ] Move crudServiceTemplate → templates/service.go
  74 - [ ] Move modelStructTemplate → templates/model.go
  75 - [ ] Move modelRepoTemplate → templates/repository.go
  76 - [ ] Move migrationUpTemplate → templates/migration.go
  77 - [ ] Move testHandlerTemplate → templates/test.go
  78 - [ ] Move dtoTemplate → templates/dto.go
  79 - [ ] Move validatorTemplate → templates/validator.go
  80 
  81 **Step 2: Create Template Loader**
  82 - [ ] Create modules/template/template_loader.go
  83 - [ ] Implement dynamic template loading
  84 - [ ] Register all templates in init()
  85 
  86 **Step 3: Refactor builtin.go**
  87 - [ ] Remove all template definitions
  88 - [ ] Keep BuiltinTemplates map
  89 - [ ] Add template metadata/versioning
  90 
  91 ### Generator Module Refactoring (597 lines)
  92 
  93 **Step 1: Extract Validation**
  94 - [ ] Create modules/generator/validator.go
  95 - [ ] Move validation logic from Process()
  96 - [ ] Move config validation helpers
  97 
  98 **Step 2: Extract Emission**
  99 - [ ] Create modules/generator/emitter.go
 100 - [ ] Move code generation logic
 101 - [ ] Move template application logic
 102 
 103 **Step 3: Refactor Main**
 104 - [ ] Update generator.go to orchestrate only
 105 - [ ] Call validator, emitter, writer in sequence
 106 - [ ] Keep to ~200 lines
 107 
 108 ### Plugin Manager Refactoring (502 lines)
 109 
 110 **Step 1: Extract Client Management**
 111 - [ ] Create modules/plugin/client_manager.go
 112 - [ ] Move createPluginClient() and client lifecycle
 113 - [ ] Move RPC initialization logic
 114 
 115 **Step 2: Extract Loading Logic**
 116 - [ ] Create modules/plugin/loader.go
 117 - [ ] Move LoadPlugin() method
 118 - [ ] Move plugin state initialization
 119 
 120 **Step 3: Enhance State Machine**
 121 - [ ] Create modules/plugin/state_machine.go
 122 - [ ] Move state transition logic
 123 - [ ] Add validation of state transitions
 124 
 125 **Step 4: Refactor Manager**
 126 - [ ] Keep only discovery, orchestration, health checks
 127 - [ ] Delegate to sub-components
 128 - [ ] Reduce to ~200 lines
 129 
 130 ### CLI Logging Refactoring
 131 
 132 **Step 1: Create Logger Adapter**
 133 - [ ] Create cmd/cli_logger.go
 134 - [ ] Implement CLILogger struct
 135 - [ ] Add PrintSuccess(), PrintWarning(), PrintError() methods
 136 
 137 **Step 2: Replace fmt.Print calls**
 138 - [ ] cmd/make.go (18 occurrences)
 139 - [ ] cmd/reviewer/reviewer.go (1 occurrence)
 140 - [ ] cmd/reviewer/main.go (2 occurrences)
 141 
 142 **Step 3: Test**
 143 - [ ] Verify structured logging works
 144 - [ ] Check CLI output format
 145 - [ ] Ensure backward compatibility
 146 
 147 ### Config Pattern Standardization
 148 
 149 **Step 1: Create Base Config**
 150 - [ ] Create core/config_base.go
 151 - [ ] Define BaseModuleConfig struct
 152 - [ ] Define ConfigValidator interface
 153 
 154 **Step 2: Update Module Configs** (5 modules)
 155 - [ ] modules/policy/config.go
 156 - [ ] modules/builder/config.go
 157 - [ ] modules/commandreg/config.go
 158 - [ ] modules/cli/config.go
 159 - [ ] modules/compiler/config.go
 160 
 161 **Step 3: Test**
 162 - [ ] Run config validation tests
 163 - [ ] Verify defaults work
 164 - [ ] Check YAML unmarshaling
 165 
 166 ---
 167 
 168 ## Testing Strategy
 169 
 170 ### Unit Tests
 171 - Test each extracted component independently
 172 - Maintain >90% coverage for all changes
 173 - Add tests for error paths
 174 
 175 ### Integration Tests
 176 Create tests/integration/ tests:
 177 - scaffold_integration_test.go (full project creation)
 178 - plugin_manager_integration_test.go (full lifecycle)
 179 - generator_integration_test.go (parse to generate)
 180 
 181 ### Regression Tests
 182 - Run full test suite after each refactoring
 183 - Benchmark performance-critical code
 184 - Verify no behavior changes
 185 
 186 ---
 187 
 188 ## Success Criteria
 189 
 190 - All files < 300 lines
 191 - All functions < 50 lines (with exceptions documented)
 192 - Cyclomatic complexity < 10 per module
 193 - Test coverage >= 90%
 194 - No circular dependencies
 195 - No performance regressions
 196 
 197 ---
 198 
 199 ## Related Documentation
 200 
 201 - Full analysis: REFACTORING_ANALYSIS.md (933 lines)
 202 - Development guide: CLAUDE.md (covers patterns)
 203 - Module patterns: core/module.go (interface definition)
 204 
 205 ---
 206 
 207 Generated: November 6, 2025
