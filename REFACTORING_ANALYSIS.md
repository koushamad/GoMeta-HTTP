     STDIN
   1 # GoMeta-HTTP Codebase Refactoring Opportunities Report
   2 
   3 ## Executive Summary
   4 
   5 This report identifies refactoring opportunities in the GoMeta-HTTP codebase across code organization, duplication, quality, architecture, and test coverage. The analysis found **18 major refactoring opportunities** with emphasis on consolidating large files, reducing duplication, improving error handling consistency, and enhancing code organization.
   6 
   7 **Key Findings:**
   8 - 5 files exceed 500 lines (should be <300 lines)
   9 - Multiple config structs follow similar but inconsistent patterns
  10 - slogAdapter duplicated across modules (should be shared utility)
  11 - fmt.Print usage in CLI instead of structured logging
  12 - Inconsistent validation patterns across modules
  13 - Heavy scaffold module doing too much (1,241 lines)
  14 
  15 ---
  16 
  17 ## 1. CODE ORGANIZATION & STRUCTURE
  18 
  19 ### 1.1 OVERSIZED MODULE FILES - HIGH PRIORITY
  20 
  21 **Issue:** Multiple module files exceed recommended 300-line limit for maintainability.
  22 
  23 | File | Lines | Issue | Priority |
  24 |------|-------|-------|----------|
  25 | modules/scaffold/scaffold.go | 1,241 | Far exceeds size limit; needs major refactoring | HIGH |
  26 | modules/template/builtin.go | 803 | Large constant definitions should be extracted | HIGH |
  27 | modules/generator/generator.go | 597 | Multiple responsibilities; needs splitting | HIGH |
  28 | modules/plugin/manager.go | 502 | Complex plugin lifecycle; needs decomposition | HIGH |
  29 | cmd/make.go | 673 | CLI command definition is too large | MEDIUM |
  30 
  31 **Recommended Refactoring Approach:**
  32 
  33 #### A. `modules/scaffold/scaffold.go` (1,241 lines) - HIGHEST PRIORITY
  34 **Current State:** Single file handling all scaffolding tasks (project init, go.mod generation, directory creation, file generation)
  35 
  36 **Recommended Split:**
  37 ```
  38 modules/scaffold/
  39 ├── scaffold.go (Core orchestrator, <200 lines)
  40 ├── config.go (ScaffoldConfig, <100 lines)
  41 ├── project_initializer.go (Project setup logic, <200 lines)
  42 ├── file_generator.go (File generation helpers, <150 lines)
  43 ├── templates/
  44 │   ├── gomod.go (Go module template, <100 lines)
  45 │   ├── gometa_yaml.go (Config template, <100 lines)
  46 │   ├── logger.go (Logger template, <100 lines)
  47 │   ├── database.go (DB template, <100 lines)
  48 │   ├── readme.go (README template, <150 lines)
  49 │   └── quickstart.go (Quickstart template, <200 lines)
  50 └── defaults.go (Default templates and configs, <50 lines)
  51 ```
  52 
  53 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/scaffold/scaffold.go` (Lines 1-1241)
  54 
  55 **Extraction Strategy:**
  56 1. Extract all `generate*()` methods into `templates/*.go` files
  57 2. Move directory structure logic to `project_initializer.go`
  58 3. Create `file_generator.go` for common file writing patterns
  59 4. Keep orchestration in main `scaffold.go`
  60 
  61 ---
  62 
  63 #### B. `modules/template/builtin.go` (803 lines) - HIGH PRIORITY
  64 **Current State:** Entire file is constant template definitions (lines 8-803)
  65 
  66 **Recommended Split:**
  67 ```
  68 modules/template/
  69 ├── builtin.go (Refactored to <100 lines, metadata + exports)
  70 ├── templates/
  71 │   ├── handler.go (CRUD handler template)
  72 │   ├── service.go (Service template)
  73 │   ├── model.go (Model template)
  74 │   ├── repository.go (Repository template)
  75 │   ├── migration.go (Migration template)
  76 │   ├── test.go (Test template)
  77 │   ├── dto.go (DTO template)
  78 │   └── validator.go (Validator template)
  79 └── template_loader.go (Dynamic template loading)
  80 ```
  81 
  82 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/template/builtin.go` (Lines 1-803)
  83 
  84 **Action Items:**
  85 1. Move each template to its own file in `templates/` subdir
  86 2. Create package-level init that registers all templates
  87 3. Add template versioning/metadata per file
  88 4. Create template composition system for inheritance
  89 
  90 ---
  91 
  92 #### C. `modules/generator/generator.go` (597 lines) - HIGH PRIORITY
  93 **Current State:** Single generator doing parsing, validation, generation, and writing
  94 
  95 **Recommended Split:**
  96 ```
  97 modules/generator/
  98 ├── generator.go (Orchestrator, <200 lines)
  99 ├── validator.go (Validation logic, <100 lines)
 100 ├── emitter.go (Code emission logic, <150 lines)
 101 ├── types.go (Types - already exists, keep)
 102 ├── result.go (Results - already exists, keep)
 103 ├── formatter.go (Formatting - already exists, keep)
 104 └── writer.go (Writing - already exists, keep)
 105 ```
 106 
 107 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/generator.go` (Lines 1-597)
 108 
 109 **Key Methods to Extract:**
 110 - `Process()` method (lines 100-300): Extract validation to `validator.go`
 111 - `emitCode()` logic: Move to `emitter.go`
 112 - Config initialization (lines 53-96): Consider moving to separate method
 113 
 114 ---
 115 
 116 #### D. `modules/plugin/manager.go` (502 lines) - MEDIUM-HIGH PRIORITY
 117 **Current State:** Single manager handling discovery, loading, lifecycle, state transitions, hooks
 118 
 119 **Recommended Split:**
 120 ```
 121 modules/plugin/
 122 ├── manager.go (Orchestrator, <200 lines)
 123 ├── loader.go (Plugin loading logic, <150 lines)
 124 ├── lifecycle.go (State management, <150 lines)
 125 ├── state.go (Already exists, keep)
 126 ├── discovery.go (Already exists, keep)
 127 └── client_factory.go (Client creation, <100 lines)
 128 ```
 129 
 130 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/plugin/manager.go` (Lines 1-502)
 131 
 132 **Methods to Extract:**
 133 - `LoadPlugin()` (lines 115-): Move plugin loading to `loader.go`
 134 - `createPluginClient()`: Move to `client_factory.go`
 135 - State transitions: Enhance existing `state.go`
 136 
 137 ---
 138 
 139 ### 1.2 SCAFFOLD MODULE RESPONSIBILITIES - HIGH PRIORITY
 140 
 141 **Issue:** Scaffold module (27 methods) is responsible for too many concerns:
 142 - Project structure creation
 143 - go.mod generation
 144 - README generation
 145 - Logger implementation
 146 - Database setup
 147 - Provider generation
 148 - CLI generation
 149 - Quick start generation
 150 
 151 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/scaffold/scaffold.go`
 152 
 153 **Recommended Refactoring:**
 154 ```
 155 Create specialized generators instead of single Scaffolder:
 156 
 157 modules/scaffold/
 158 ├── project_scaffolder.go (Project initialization only, <200 lines)
 159 ├── generators/
 160 │   ├── gomod_generator.go (Go module generation)
 161 │   ├── config_generator.go (gometa.yaml generation)
 162 │   ├── docs_generator.go (README, quickstart generation)
 163 │   ├── logger_generator.go (Logger template generation)
 164 │   ├── database_generator.go (Database template generation)
 165 │   └── provider_generator.go (Provider generation)
 166 └── template_manager.go (Centralized template loading)
 167 ```
 168 
 169 **Benefits:**
 170 - Each generator has single responsibility
 171 - Easier to test individual generators
 172 - Simpler to extend with new generators
 173 - Better code reuse across generators
 174 
 175 ---
 176 
 177 ### 1.3 LOGGER IMPLEMENTATION DUPLICATION - HIGH PRIORITY
 178 
 179 **Issue:** Logger implementation duplicated in scaffold module
 180 
 181 **File Path:** 
 182 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/scaffold/scaffold.go` (Lines 185-235)
 183 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/plugin/manager.go` (Lines 42-61 - slogAdapter)
 184 
 185 **Current Code:**
 186 ```go
 187 // In scaffold.go (lines 185-210)
 188 func (l *Logger) Info(message string) { ... }
 189 func (l *Logger) Infof(format string, args ...interface{}) { ... }
 190 func (l *Logger) Error(message string) { ... }
 191 // ... 6 more methods
 192 
 193 // In plugin/manager.go (lines 42-61)
 194 type slogAdapter struct { logger *slog.Logger }
 195 func (s *slogAdapter) Debug(msg string, args ...interface{}) { ... }
 196 func (s *slogAdapter) Info(msg string, args ...interface{}) { ... }
 197 // ... 2 more methods
 198 ```
 199 
 200 **Recommended Refactoring:**
 201 Create shared logger adapter in `core/logger_adapters.go`:
 202 ```go
 203 // core/logger_adapters.go
 204 package core
 205 
 206 type LoggerAdapter interface {
 207     Debug(msg string, args ...interface{})
 208     Info(msg string, args ...interface{})
 209     Warn(msg string, args ...interface{})
 210     Error(msg string, args ...interface{})
 211 }
 212 
 213 type slogAdapter struct {
 214     logger *slog.Logger
 215 }
 216 
 217 func NewSlogAdapter(logger *slog.Logger) LoggerAdapter {
 218     return &slogAdapter{logger: logger}
 219 }
 220 ```
 221 
 222 **Action Items:**
 223 1. Create `core/logger_adapters.go` with shared adapters
 224 2. Update `modules/plugin/manager.go` to use `core.NewSlogAdapter()`
 225 3. Update scaffold to use shared adapter
 226 4. Deprecate inline logger implementations in modules
 227 
 228 ---
 229 
 230 ## 2. CODE DUPLICATION
 231 
 232 ### 2.1 CONFIGURATION STRUCTURE PATTERNS - MEDIUM PRIORITY
 233 
 234 **Issue:** Multiple config structs follow similar patterns but lack consistency
 235 
 236 **Files Affected:**
 237 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/policy/config.go` (Lines 1-49)
 238 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/builder/config.go` (Lines 1-80)
 239 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/commandreg/config.go`
 240 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/cli/config.go`
 241 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/compiler/config.go`
 242 
 243 **Pattern Duplication:**
 244 ```go
 245 // All configs follow this pattern:
 246 type XxxConfig struct {
 247     Enabled bool        // Always present
 248     OutputDir string    // Often present
 249     CacheEnabled bool   // Common in several
 250     Timeout int         // Common timeouts
 251 }
 252 
 253 func DefaultXxxConfig() *XxxConfig {
 254     return &XxxConfig{
 255         Enabled: true,
 256         OutputDir: "generated/xxx",
 257         CacheEnabled: true,
 258         Timeout: 300,
 259     }
 260 }
 261 ```
 262 
 263 **Recommended Refactoring:**
 264 
 265 Create base config interface in `core/config_base.go`:
 266 ```go
 267 package core
 268 
 269 type BaseModuleConfig struct {
 270     Enabled      bool
 271     OutputDir    string
 272     CacheEnabled bool
 273     CacheTTL     int // seconds
 274     Verbose      bool
 275     Timeout      int // seconds
 276 }
 277 
 278 type ConfigValidator interface {
 279     Validate() error
 280 }
 281 ```
 282 
 283 Then embed in module configs:
 284 ```go
 285 // modules/policy/config.go
 286 type PolicyConfig struct {
 287     BaseModuleConfig
 288     
 289     // Policy-specific fields
 290     PolicyFiles []string
 291     EnforcementMode EnforcementMode
 292 }
 293 
 294 func (c *PolicyConfig) Validate() error {
 295     // Policy-specific validation
 296 }
 297 ```
 298 
 299 **Benefits:**
 300 - Consistency across modules
 301 - Less boilerplate
 302 - Shared validation logic
 303 - Easier to add new modules
 304 
 305 ---
 306 
 307 ### 2.2 CONTEXT RETRIEVAL PATTERN DUPLICATION - MEDIUM PRIORITY
 308 
 309 **Issue:** 68 occurrences of `ctx.Logger.*(...)` patterns across modules indicate repeated error checking patterns
 310 
 311 **Example Pattern Found:**
 312 ```go
 313 // Repeated ~100+ times across modules
 314 data, ok := ctx.Get("expected_key")
 315 if !ok {
 316     ctx.Logger.Error("key not found", "key", "expected_key")
 317     return err
 318 }
 319 
 320 // Another common pattern
 321 if err := doSomething(); err != nil {
 322     ctx.Logger.Error("operation failed", "error", err)
 323     return fmt.Errorf("failed to X: %w", err)
 324 }
 325 ```
 326 
 327 **Recommended Refactoring:**
 328 
 329 Create helper functions in `core/context_helpers.go`:
 330 ```go
 331 package core
 332 
 333 func (c *Context) MustGetOrError(key string) (interface{}, error) {
 334     val, ok := c.Get(key)
 335     if !ok {
 336         c.Logger.Error("required context key not found", "key", key)
 337         return nil, fmt.Errorf("required key '%s' not found", key)
 338     }
 339     return val, nil
 340 }
 341 
 342 func (c *Context) GetWithDefault(key string, defaultVal interface{}) interface{} {
 343     val, ok := c.Get(key)
 344     if !ok {
 345         return defaultVal
 346     }
 347     return val
 348 }
 349 
 350 func (c *Context) GetTyped[T any](key string) (T, bool) {
 351     val, ok := c.Get(key)
 352     if !ok {
 353         return *new(T), false
 354     }
 355     typed, ok := val.(T)
 356     return typed, ok
 357 }
 358 ```
 359 
 360 **File Path:** Create `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/context_helpers.go`
 361 
 362 **Usage Impact:** Would reduce boilerplate in ~15-20 modules
 363 
 364 ---
 365 
 366 ### 2.3 VALIDATION PATTERN DUPLICATION - MEDIUM PRIORITY
 367 
 368 **Issue:** Similar validation patterns repeated across modules without shared utilities
 369 
 370 **Examples:**
 371 - Policy config validation (PolicyConfig)
 372 - Builder config validation (BuilderConfig)
 373 - Compiler config validation (CompilerConfig)
 374 - CLI config validation (CliConfig)
 375 
 376 **Current Duplication:** Each module implements validation separately with no shared patterns
 377 
 378 **Recommended Solution:**
 379 
 380 Create validation framework in `core/validators.go` (already exists but should be enhanced):
 381 
 382 ```go
 383 package core
 384 
 385 // ConfigValidator defines what configs must implement
 386 type ConfigValidator interface {
 387     Validate() error
 388 }
 389 
 390 // ValidatorRegistry allows registration of custom validators
 391 type ValidatorRegistry struct {
 392     validators map[string]func(interface{}) error
 393 }
 394 
 395 func (vr *ValidatorRegistry) Validate(name string, config interface{}) error {
 396     if validator, ok := vr.validators[name]; ok {
 397         return validator(config)
 398     }
 399     // Fall back to interface method if available
 400     if cv, ok := config.(ConfigValidator); ok {
 401         return cv.Validate()
 402     }
 403     return nil
 404 }
 405 ```
 406 
 407 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/validators.go`
 408 
 409 ---
 410 
 411 ## 3. CODE QUALITY ISSUES
 412 
 413 ### 3.1 INCONSISTENT LOGGING IN CLI COMMANDS - MEDIUM PRIORITY
 414 
 415 **Issue:** CLI commands use `fmt.Print*()` instead of structured logging
 416 
 417 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/make.go` (Lines 1-673)
 418 
 419 **Examples:**
 420 ```go
 421 // Lines with fmt.Print (found 18 occurrences):
 422 fmt.Println("🚀 GoMeta Interactive Model Builder")
 423 fmt.Printf("✓ Application '%s' created successfully!\n\n", appName)
 424 fmt.Printf("\n✓ Selected application: %s\n\n", selectedApp)
 425 
 426 // Should be:
 427 ctx.Logger.Info("GoMeta interactive model builder started")
 428 ctx.Logger.Info("Application created successfully", "app", appName)
 429 ctx.Logger.Info("Application selected", "app", selectedApp)
 430 ```
 431 
 432 **Affected Files:**
 433 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/make.go` (18 occurrences)
 434 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/reviewer/main.go` (2 occurrences)
 435 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/reviewer/reviewer.go` (1 occurrence)
 436 
 437 **Recommended Refactoring:**
 438 
 439 Create `cmd/logger.go` helper:
 440 ```go
 441 package cmd
 442 
 443 import "log/slog"
 444 
 445 type CLILogger struct {
 446     logger *slog.Logger
 447 }
 448 
 449 func (cl *CLILogger) PrintSuccess(msg string) {
 450     cl.logger.Info(msg)
 451     // Also print to console with ✓ prefix if verbose
 452 }
 453 
 454 func (cl *CLILogger) PrintWarning(msg string) {
 455     cl.logger.Warn(msg)
 456 }
 457 
 458 func (cl *CLILogger) PrintError(msg string, err error) {
 459     cl.logger.Error(msg, "error", err)
 460 }
 461 ```
 462 
 463 **Action Items:**
 464 1. Update all CLI commands to use structured logging
 465 2. Keep human-friendly output for interactive commands
 466 3. Ensure proper log levels (Info, Warn, Error)
 467 4. Make output machine-parseable with proper logging
 468 
 469 ---
 470 
 471 ### 3.2 ERROR HANDLING INCONSISTENCY - MEDIUM PRIORITY
 472 
 473 **Issue:** Inconsistent error handling patterns across modules
 474 
 475 **Examples Found:**
 476 ```go
 477 // Pattern 1: Good (with context)
 478 if err != nil {
 479     return fmt.Errorf("failed to parse model '%s': %w", filename, err)
 480 }
 481 
 482 // Pattern 2: Poor (logging but returning error)
 483 if err != nil {
 484     ctx.Logger.Error("failed to parse", "error", err)
 485     return fmt.Errorf("parse failed: %w", err)  // Duplicate reporting
 486 }
 487 
 488 // Pattern 3: Silent failure
 489 if err != nil {
 490     ctx.Logger.Error("operation failed", "error", err)
 491     return nil  // Error silently ignored!
 492 }
 493 ```
 494 
 495 **File Path:** Throughout modules, especially:
 496 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/plugin/manager.go`
 497 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/generator.go`
 498 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/scaffold/scaffold.go`
 499 
 500 **Recommended Guidelines:**
 501 
 502 Create `core/error_handling.go`:
 503 ```go
 504 package core
 505 
 506 // Rule 1: Return errors without logging at callee level
 507 // Log at the point where error is handled (caller level)
 508 func (m *MyModule) Process(ctx *Context) error {
 509     data, ok := ctx.Get("key")
 510     if !ok {
 511         return fmt.Errorf("required data 'key' not found in context")  // No log here
 512     }
 513     return nil
 514 }
 515 
 516 // Caller logs the error
 517 if err := module.Process(ctx); err != nil {
 518     ctx.Logger.Error("module process failed", "error", err)  // Log here
 519     return err
 520 }
 521 
 522 // Rule 2: Use error wrapping for context
 523 if err != nil {
 524     return fmt.Errorf("failed to load %s: %w", filename, err)
 525 }
 526 
 527 // Rule 3: Never silently ignore errors
 528 // Bad: if err != nil { ctx.Logger.Error(...); return nil }
 529 // Good: if err != nil { return fmt.Errorf(...) }
 530 ```
 531 
 532 **Action Items:**
 533 1. Audit error handling in all modules
 534 2. Remove duplicate error logging
 535 3. Ensure errors are wrapped with context
 536 4. Document error handling strategy in CLAUDE.md
 537 
 538 ---
 539 
 540 ### 3.3 MISSING ERROR RECOVERY PATTERNS - MEDIUM PRIORITY
 541 
 542 **Issue:** Some modules lack graceful error recovery
 543 
 544 **File Path:** 
 545 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/plugin/manager.go` (LoadPlugin method lacks recovery)
 546 - `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/generator.go` (Process method)
 547 
 548 **Example Gap:** `modules/plugin/manager.go` Lines 115-200 have complex error paths but no recovery mechanism
 549 
 550 **Recommendation:** Utilize existing error recovery system:
 551 ```go
 552 // Use existing errors.Recovery (already implemented)
 553 recovery := errors.NewRecovery(ctx.Logger)
 554 recovery.Register(errors.CodePluginLoadFailed, func(err error) error {
 555     ctx.Logger.Info("attempting plugin load recovery", "error", err)
 556     // Try alternative loading strategy
 557     return nil
 558 })
 559 ```
 560 
 561 ---
 562 
 563 ## 4. ARCHITECTURE CONCERNS
 564 
 565 ### 4.1 MODULE INTERFACE INCONSISTENCY - MEDIUM PRIORITY
 566 
 567 **Issue:** While all modules implement Module interface, some add unneeded complexity
 568 
 569 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/module.go` (interface definition)
 570 
 571 **Observation:** All module implementations follow the pattern correctly, but some (like plugin.Manager) have complex initialization and lifecycle that could be better separated.
 572 
 573 **Recommendation:** Create specialized module types for different patterns:
 574 
 575 ```go
 576 // core/module_types.go
 577 package core
 578 
 579 // SimpleModule for stateless modules (parser, template)
 580 type SimpleModule interface {
 581     Module
 582     // No additional methods needed
 583 }
 584 
 585 // StatefulModule for modules managing internal state (plugin.Manager)
 586 type StatefulModule interface {
 587     Module
 588     State() interface{}  // Expose state for testing/debugging
 589 }
 590 
 591 // ConfigurableModule for modules with complex configuration
 592 type ConfigurableModule interface {
 593     Module
 594     GetConfig() interface{}
 595     SetConfig(interface{}) error
 596 }
 597 ```
 598 
 599 **Benefits:**
 600 - Clearer intent for each module type
 601 - Easier to create module factories
 602 - Better testing strategies per type
 603 
 604 ---
 605 
 606 ### 4.2 DEPENDENCY INJECTION PATTERNS - MEDIUM PRIORITY
 607 
 608 **Issue:** Inconsistent dependency injection approach across modules
 609 
 610 **Current Patterns Found:**
 611 ```go
 612 // Pattern 1: Config passed to Init()
 613 func (p *Parser) Init(ctx *core.Context) error {
 614     config := ctx.Config  // Get from context
 615 }
 616 
 617 // Pattern 2: Dependencies retrieved from context
 618 func (g *GeneratorModule) Process(ctx *core.Context) error {
 619     structs, _ := ctx.Get("parser.structs")  // Get from context
 620 }
 621 
 622 // Pattern 3: Mixed approach (some deps in constructor, some in methods)
 623 type PluginManager struct {
 624     config *ManagerConfig  // In constructor
 625     hooks  *EventHooks     // In constructor
 626     // But retrieves plugins from internal map
 627 }
 628 ```
 629 
 630 **Recommendation:** Establish consistent DI pattern:
 631 
 632 ```go
 633 // core/module_factory.go
 634 package core
 635 
 636 type ModuleFactory struct {
 637     registry *Registry
 638     config   *Config
 639 }
 640 
 641 func (mf *ModuleFactory) CreateModule(name string) (Module, error) {
 642     // Centralized module instantiation
 643     switch name {
 644     case "parser":
 645         return parser.NewParser(), nil
 646     case "plugin":
 647         return plugin.NewManager(mf.config.Modules.Plugin), nil
 648     // ... etc
 649     }
 650 }
 651 ```
 652 
 653 ---
 654 
 655 ### 4.3 PLUGIN MANAGER COMPLEXITY - MEDIUM PRIORITY
 656 
 657 **Issue:** PluginManager has too many responsibilities for a module
 658 
 659 **Current Responsibilities:**
 660 1. Plugin discovery
 661 2. Plugin loading/unloading
 662 3. RPC client management
 663 4. State transition validation
 664 5. Security sandbox creation
 665 6. Event hook management
 666 7. Health checks
 667 8. Lifecycle management
 668 
 669 **File Path:** `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/plugin/manager.go` (502 lines)
 670 
 671 **Recommended Decomposition:**
 672 
 673 ```
 674 modules/plugin/
 675 ├── manager.go (Pure orchestration, <150 lines)
 676 ├── client_manager.go (RPC client lifecycle, <100 lines)
 677 ├── security_manager.go (Security sandbox creation, <100 lines)
 678 ├── state_machine.go (Enhanced state transitions, <100 lines)
 679 ├── lifecycle.go (Already exists, enhance)
 680 └── discovery.go (Already exists, enhance)
 681 ```
 682 
 683 **Benefits:**
 684 - Each responsibility testable independently
 685 - Easier to understand each component
 686 - Better error isolation
 687 - Simpler to extend
 688 
 689 ---
 690 
 691 ## 5. TEST COVERAGE GAPS
 692 
 693 ### 5.1 INTEGRATION TESTS FOR LARGE MODULES - MEDIUM PRIORITY
 694 
 695 **Issue:** Large modules with complex lifecycle lack integration tests
 696 
 697 **Affected Modules:**
 698 1. `modules/scaffold/scaffold.go` - No integration tests found in brief scan
 699 2. `modules/plugin/manager.go` - Has some but could be more comprehensive
 700 3. `modules/generator/generator.go` - Unit tests exist, but end-to-end gaps
 701 
 702 **Recommendation:** Create integration test suites:
 703 
 704 ```
 705 tests/integration/
 706 ├── scaffold_integration_test.go (Project creation end-to-end)
 707 ├── plugin_manager_integration_test.go (Full lifecycle)
 708 ├── generator_integration_test.go (Parse -> Generate flow)
 709 └── fixtures/
 710     ├── test_projects/
 711     ├── test_plugins/
 712     └── test_models/
 713 ```
 714 
 715 **Example Test Structure:**
 716 ```go
 717 func TestScaffoldFullProjectCreation(t *testing.T) {
 718     // 1. Create config
 719     // 2. Initialize scaffolder
 720     // 3. Create project
 721     // 4. Verify directory structure
 722     // 5. Verify generated files
 723     // 6. Verify file contents
 724     // 7. Cleanup
 725 }
 726 ```
 727 
 728 ---
 729 
 730 ### 5.2 ERROR PATH TESTING - MEDIUM PRIORITY
 731 
 732 **Issue:** Some error paths in large files not adequately tested
 733 
 734 **Specifically:**
 735 - `modules/scaffold/scaffold.go` - File generation error paths
 736 - `modules/plugin/manager.go` - Plugin loading error scenarios
 737 - `modules/generator/generator.go` - Validation error handling
 738 
 739 **Recommendation:** Add error scenario tests:
 740 
 741 ```go
 742 func TestPluginManagerLoadErrorScenarios(t *testing.T) {
 743     tests := []struct {
 744         name    string
 745         setup   func(*PluginManager)
 746         plugin  string
 747         wantErr bool
 748         errType string
 749     }{
 750         {
 751             name: "plugin not found",
 752             setup: func(pm *PluginManager) {},
 753             plugin: "nonexistent",
 754             wantErr: true,
 755             errType: "not found",
 756         },
 757         {
 758             name: "invalid plugin state transition",
 759             setup: func(pm *PluginManager) {
 760                 // Pre-load plugin
 761             },
 762             plugin: "test-plugin",
 763             wantErr: true,
 764             errType: "state transition",
 765         },
 766     }
 767 }
 768 ```
 769 
 770 ---
 771 
 772 ## 6. REFACTORING PRIORITY MATRIX
 773 
 774 ### Highest Priority (Do First)
 775 
 776 1. **Extract Large Files** - Scaffold module (1,241 lines)
 777    - Impact: HIGH - Makes module maintainable
 778    - Effort: HIGH - 4-6 hours
 779    - Risk: MEDIUM - Requires careful refactoring
 780 
 781 2. **Consolidate Logger Adapters** - slogAdapter duplication
 782    - Impact: MEDIUM - Reduces duplication
 783    - Effort: LOW - 1-2 hours
 784    - Risk: LOW - Straightforward move
 785 
 786 3. **Fix CLI Logging** - fmt.Print in cmd/make.go
 787    - Impact: MEDIUM - Improves observability
 788    - Effort: LOW - 2-3 hours
 789    - Risk: LOW - Automated refactoring possible
 790 
 791 ### High Priority (Do Next)
 792 
 793 4. **Extract Template Constants** - builtin.go (803 lines)
 794    - Impact: MEDIUM - Better organization
 795    - Effort: MEDIUM - 3-4 hours
 796    - Risk: LOW - Constants don't have dependencies
 797 
 798 5. **Standardize Config Patterns** - BaseModuleConfig
 799    - Impact: MEDIUM - Consistency
 800    - Effort: MEDIUM - 3-4 hours
 801    - Risk: MEDIUM - Affects multiple modules
 802 
 803 6. **Improve Error Handling** - Consistency audit
 804    - Impact: MEDIUM - Reliability
 805    - Effort: MEDIUM - 4-5 hours
 806    - Risk: LOW - Can be done incrementally
 807 
 808 ### Medium Priority (Do Subsequently)
 809 
 810 7. **Decompose Generator Module** - 597 lines
 811    - Impact: MEDIUM - Better testability
 812    - Effort: MEDIUM - 3-4 hours
 813    - Risk: MEDIUM - Many dependent modules
 814 
 815 8. **Refactor Plugin Manager** - 502 lines
 816    - Impact: MEDIUM - Clarity
 817    - Effort: MEDIUM - 4-5 hours
 818    - Risk: MEDIUM - Complex lifecycle
 819 
 820 ---
 821 
 822 ## 7. IMPLEMENTATION ROADMAP
 823 
 824 ### Phase 1: Foundation (Week 1)
 825 - [ ] Extract logger adapters to `core/logger_adapters.go`
 826 - [ ] Add context helper methods to `core/context_helpers.go`
 827 - [ ] Fix all CLI logging (cmd/make.go, cmd/reviewer/)
 828 - [ ] Create and document error handling guidelines
 829 
 830 ### Phase 2: Config & Patterns (Week 2)
 831 - [ ] Create BaseModuleConfig in core
 832 - [ ] Refactor all module configs to use base
 833 - [ ] Create config validation framework enhancement
 834 - [ ] Add module factory pattern
 835 
 836 ### Phase 3: Large File Extraction (Weeks 3-4)
 837 - [ ] Extract template builtin.go into templates/ directory
 838 - [ ] Split scaffold.go into generators/ structure
 839 - [ ] Decompose generator.go into separate concerns
 840 - [ ] Refactor plugin manager into components
 841 
 842 ### Phase 4: Testing & Validation (Week 5)
 843 - [ ] Add integration tests for large modules
 844 - [ ] Add error scenario tests
 845 - [ ] Run full test suite post-refactoring
 846 - [ ] Update documentation
 847 
 848 ---
 849 
 850 ## 8. EXPECTED OUTCOMES
 851 
 852 ### Code Quality Improvements
 853 - Reduced average file size (from 500+ to <300 lines)
 854 - Improved testability of large modules
 855 - Better code reuse (shared utilities)
 856 - Consistent patterns across codebase
 857 
 858 ### Developer Experience
 859 - Easier to understand individual modules
 860 - Faster navigation through code
 861 - Clearer error messages
 862 - Better logging for debugging
 863 
 864 ### Maintenance Benefits
 865 - Lower cyclomatic complexity in large files
 866 - Easier to locate and fix bugs
 867 - Simpler to add new features
 868 - Better separation of concerns
 869 
 870 ---
 871 
 872 ## 9. DETAILED FILE LISTINGS
 873 
 874 ### Summary of Files Requiring Refactoring
 875 
 876 1. **Core Architecture**
 877    - Create: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/logger_adapters.go`
 878    - Create: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/context_helpers.go`
 879    - Enhance: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/core/validators.go`
 880 
 881 2. **Large Module Files**
 882    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/scaffold/scaffold.go` (1,241 lines)
 883    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/template/builtin.go` (803 lines)
 884    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/generator.go` (597 lines)
 885    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/plugin/manager.go` (502 lines)
 886 
 887 3. **CLI Commands**
 888    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/make.go` (673 lines)
 889    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/reviewer/reviewer.go`
 890    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/cmd/reviewer/main.go`
 891 
 892 4. **Module Configs**
 893    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/policy/config.go`
 894    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/builder/config.go`
 895    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/commandreg/config.go`
 896    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/cli/config.go`
 897    - Refactor: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/compiler/config.go`
 898 
 899 ---
 900 
 901 ## 10. SUCCESS METRICS
 902 
 903 ### Metrics to Track
 904 - Average Go file size (target: <300 lines)
 905 - Maximum function length (target: <50 lines)
 906 - Test coverage maintenance (target: >90%)
 907 - Code duplication ratio (target: <5%)
 908 - Cyclomatic complexity per module (target: <10)
 909 
 910 ### Validation Steps
 911 1. All refactored code passes linting
 912 2. All tests pass (unit and integration)
 913 3. No regression in test coverage
 914 4. Performance benchmarks unchanged
 915 5. Documentation updated
 916 
 917 ---
 918 
 919 **Report Generated:** November 6, 2025
 920 **Codebase:** GoMeta-HTTP
 921 **Total Issues Found:** 18 major refactoring opportunities
 922 **Estimated Effort:** 20-25 engineering hours across 5 weeks
