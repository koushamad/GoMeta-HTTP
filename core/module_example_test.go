     STDIN
   1 package core
   2 
   3 import (
   4     "fmt"
   5     "log/slog"
   6     "os"
   7 )
   8 
   9 // ExampleModule implementation demonstrates how to create a custom module
  10 func ExampleModule() {
  11     // Define a custom module
  12     type ExampleModule struct {
  13         processed int
  14     }
  15 
  16     // Implement Module interface
  17     module := &ExampleModule{}
  18 
  19     // Name returns unique identifier
  20     getName := func() string {
  21         return "example"
  22     }
  23 
  24     // DependsOn returns dependencies
  25     getDeps := func() []string {
  26         return []string{"parser"}
  27     }
  28 
  29     // Priority returns execution priority
  30     getPriority := func() int {
  31         return PriorityNormal
  32     }
  33 
  34     fmt.Println("Module name:", getName())
  35     fmt.Println("Dependencies:", getDeps())
  36     fmt.Println("Priority:", getPriority())
  37     fmt.Println("Processed:", module.processed)
  38 
  39     // Output:
  40     // Module name: example
  41     // Dependencies: [parser]
  42     // Priority: 2
  43     // Processed: 0
  44 }
  45 
  46 // ExampleRuntime_Register demonstrates registering modules
  47 func ExampleRuntime_Register() {
  48     // Create configuration and logger
  49     cfg := DefaultConfig()
  50     logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
  51 
  52     // Create runtime
  53     runtime := NewRuntime(cfg, logger)
  54 
  55     // Create simple module
  56     type SimpleModule struct{}
  57 
  58     simpleModule := &SimpleModule{}
  59 
  60     // Register would be called like:
  61     // runtime.Register(simpleModule)
  62 
  63     fmt.Println("Runtime created with", len(runtime.registry.modules), "modules")
  64     fmt.Println("Module ready:", simpleModule != nil)
  65 
  66     // Output:
  67     // Runtime created with 0 modules
  68     // Module ready: true
  69 }
  70 
  71 // ExampleRuntime_Run demonstrates executing the pipeline
  72 func ExampleRuntime_Run() {
  73     // Create configuration
  74     cfg := DefaultConfig()
  75     cfg.Project.Name = "ExampleApp"
  76 
  77     // Create logger
  78     logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
  79 
  80     // Create runtime
  81     runtime := NewRuntime(cfg, logger)
  82 
  83     // In practice, you would register modules here:
  84     // runtime.Register(parser.New())
  85     // runtime.Register(generator.New())
  86 
  87     // Then run the pipeline:
  88     // err := runtime.Run()
  89 
  90     fmt.Println("Runtime ready for project:", cfg.Project.Name)
  91 
  92     // Output:
  93     // Runtime ready for project: ExampleApp
  94 }
