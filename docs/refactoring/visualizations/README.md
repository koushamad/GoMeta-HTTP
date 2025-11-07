     STDIN
   1 # GoMeta-HTTP Dependency Visualizations
   2 
   3 This directory contains Graphviz DOT format dependency graphs for the GoMeta-HTTP codebase.
   4 
   5 ## Files
   6 
   7 - `module-dependencies.dot` - Module-level dependency graph (12 modules)
   8 - `core-dependencies.dot` - Core package internal structure (16 files)
   9 - `cross-package-imports.dot` - Package-level architecture (8 major groups)
  10 
  11 ## Viewing the Graphs
  12 
  13 ### Option 1: Render to Image (Requires Graphviz)
  14 
  15 ```bash
  16 # Install Graphviz
  17 # macOS: brew install graphviz
  18 # Ubuntu: sudo apt-get install graphviz
  19 
  20 # Generate PNG images
  21 dot -Tpng module-dependencies.dot -o module-dependencies.png
  22 dot -Tpng core-dependencies.dot -o core-dependencies.png
  23 dot -Tpng cross-package-imports.dot -o cross-package-imports.png
  24 
  25 # Generate SVG (recommended for web)
  26 dot -Tsvg module-dependencies.dot -o module-dependencies.svg
  27 dot -Tsvg core-dependencies.dot -o core-dependencies.svg
  28 dot -Tsvg cross-package-imports.dot -o cross-package-imports.svg
  29 ```
  30 
  31 ### Option 2: Online Viewer (No Installation)
  32 
  33 Visit https://dreampuf.github.io/GraphvizOnline/ and paste the DOT file content.
  34 
  35 ## Key Findings
  36 
  37 ### Module Dependencies
  38 - **12 modules**, **38,738 LOC total**
  39 - **Zero circular dependencies** ✓
  40 - **Parser is hub**: Used by 5 modules (highest coupling)
  41 - **Generator is critical path**: P0 priority module
  42 
  43 ### Core Package
  44 - **3,153 LOC** organized into **7 subsystems**
  45 - **runtime.go**: Acceptable orchestrator (300 LOC)
  46 - **config.go**: Refactor recommended (600 LOC)
  47 - All modules depend on: module.go, context.go, config.go
  48 
  49 ### Package Architecture
  50 - **Clear 5-layer architecture** (0-4)
  51 - **Only 7 cross-module imports** (excellent isolation)
  52 - **Parser hub pattern**: Intentional design
  53 - **Tight coupling**: Parser (5 deps), Generator (bridge)
  54 
  55 ## Analysis Date
  56 
  57 November 7, 2025
  58 
  59 ## Related Documentation
  60 
  61 - `../REDESIGN_AUDIT.md` - Complete analysis document
  62 - Section 3: Module Dependencies & Relationships
  63 - Section 8: Circular Dependencies & Tight Coupling
  64 - Section 13: Integration Points & API Boundaries
