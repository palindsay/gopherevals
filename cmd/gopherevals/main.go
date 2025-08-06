package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/gopherevals/gopherevals/pkg/client"
	"github.com/gopherevals/gopherevals/pkg/core"
	"github.com/gopherevals/gopherevals/pkg/dataset"
	"github.com/gopherevals/gopherevals/pkg/evaluate"
	"github.com/gopherevals/gopherevals/pkg/evaluators"
	"github.com/gopherevals/gopherevals/pkg/tracing"
	"gopkg.in/yaml.v3"
)

var (
	version = "1.0.0"
)

// CLI command configuration
type cliArgs struct {
	configFile  string
	verbose     bool
	showVersion bool
	showHelp    bool
	command     string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// run executes the CLI application with proper error handling
func run() error {
	args, err := parseArgs()
	if err != nil {
		return fmt.Errorf("failed to parse arguments: %w", err)
	}

	return executeCommand(args)
}

// parseArgs parses and validates command-line arguments
func parseArgs() (*cliArgs, error) {
	// Handle global flags first
	showVersion := false
	showHelp := false

	// Check for version or help before full parsing
	for _, arg := range os.Args[1:] {
		if arg == "-version" || arg == "--version" {
			showVersion = true
			break
		}
		if arg == "-h" || arg == "--help" || arg == "help" {
			showHelp = true
			break
		}
	}

	if showVersion {
		return &cliArgs{showVersion: true}, nil
	}

	if showHelp || len(os.Args) < 2 {
		return &cliArgs{showHelp: true}, nil
	}

	// Extract command
	command := os.Args[1]

	// For "run" command, parse the flags from remaining arguments
	if command == "run" {
		// Create a new flag set for the run command
		runFlags := flag.NewFlagSet("run", flag.ContinueOnError)
		runFlags.Usage = func() {
			fmt.Fprintf(os.Stderr, "GopherEvals - LLM/Agent Evaluation Framework v%s\n\n", version)
			fmt.Fprintf(os.Stderr, "Usage: gopherevals run -c config.yaml\n\n")
			fmt.Fprintf(os.Stderr, "Commands:\n")
			fmt.Fprintf(os.Stderr, "  run    Run an evaluation based on configuration file\n\n")
			fmt.Fprintf(os.Stderr, "Options for 'run' command:\n")
			runFlags.PrintDefaults()
			fmt.Fprintf(os.Stderr, "\nExample:\n")
			fmt.Fprintf(os.Stderr, "  gopherevals run -c config.yaml\n")
			fmt.Fprintf(os.Stderr, "  gopherevals run --config evaluation.yaml -v\n")
		}

		configFile := runFlags.String("c", "", "Configuration file path (YAML)")
		configPath := runFlags.String("config", "", "Configuration file path (YAML) - alias for -c")
		verbose := runFlags.Bool("v", false, "Verbose output")
		help := runFlags.Bool("h", false, "Show help for run command")

		// Parse flags starting from the second argument (after "run")
		if err := runFlags.Parse(os.Args[2:]); err != nil {
			if err == flag.ErrHelp {
				return &cliArgs{showHelp: true, command: "run"}, nil
			}
			return nil, fmt.Errorf("failed to parse run command flags: %w", err)
		}

		if *help {
			return &cliArgs{showHelp: true, command: "run"}, nil
		}

		// Determine config file path
		cfgPath := *configFile
		if cfgPath == "" {
			cfgPath = *configPath
		}

		return &cliArgs{
			configFile: cfgPath,
			verbose:    *verbose,
			command:    command,
		}, nil
	}

	return &cliArgs{
		command: command,
	}, nil
}

// executeCommand executes the appropriate command based on parsed arguments
func executeCommand(args *cliArgs) error {
	// Handle version flag
	if args.showVersion {
		fmt.Printf("GopherEvals v%s\n", version)
		return nil
	}

	// Handle help flag
	if args.showHelp || args.command == "" {
		flag.Usage()
		return nil
	}

	// Handle commands
	switch args.command {
	case "run":
		if args.configFile == "" {
			flag.Usage()
			return fmt.Errorf("configuration file required. Use -c or --config flag")
		}
		return runEvaluation(args.configFile, args.verbose)
	default:
		flag.Usage()
		return fmt.Errorf("unknown command: %s", args.command)
	}
}

func runEvaluation(configPath string, verbose bool) error {
	// Load configuration
	config, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize tracing if enabled
	if config.Tracing.Enabled {
		if err := initTracing(config.Tracing); err != nil {
			return fmt.Errorf("failed to initialize tracing: %w", err)
		}
	}

	// Create model
	model, err := createModel(config.Model)
	if err != nil {
		return fmt.Errorf("failed to create model: %w", err)
	}

	// Load dataset
	ds, err := dataset.LoadDataset(config.Dataset.Path)
	if err != nil {
		return fmt.Errorf("failed to load dataset: %w", err)
	}

	// Create evaluators
	evalList, err := createEvaluators(config.Evaluators, model)
	if err != nil {
		return fmt.Errorf("failed to create evaluators: %w", err)
	}

	// Configure runner
	runConfig := &evaluate.RunConfig{
		Verbose:      verbose,
		OutputFile:   config.Output.File,
		OutputFormat: config.Output.Format,
		Parallel:     false, // Can be made configurable
	}

	// Run evaluation
	ctx := context.Background()
	run, err := evaluate.Run(ctx, model, ds, evalList, runConfig)
	if err != nil {
		return fmt.Errorf("evaluation failed: %w", err)
	}

	// Print results if console output is enabled
	if config.Output.Console {
		printResults(run)
	}

	return nil
}

func loadConfig(path string) (*core.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config core.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if config.Output.Format == "" {
		config.Output.Format = "json"
	}
	if config.Tracing.ServiceName == "" {
		config.Tracing.ServiceName = "gopherevals"
	}
	if config.Tracing.ExporterType == "" {
		config.Tracing.ExporterType = "otlp"
	}

	return &config, nil
}

func initTracing(config core.TracingConfig) error {
	return tracing.InitTracerWithExporter(
		config.ServiceName,
		config.Endpoint,
		config.ExporterType,
	)
}

func createModel(config core.ModelConfig) (core.Model, error) {
	// Handle mock provider first
	if strings.ToLower(config.Provider) == "mock" {
		return &MockModel{name: config.Name}, nil
	}

	// Check for mock credentials or explicit mock request
	if apiKey, ok := config.Config["api_key"].(string); ok && apiKey == "mock-key" {
		return &MockModel{name: config.Name}, nil
	}
	if strings.Contains(strings.ToLower(config.Name), "mock") {
		return &MockModel{name: config.Name}, nil
	}

	// Use the factory to create the client
	factory := client.NewModelFactory()

	// Merge legacy Name field into config if present
	clientConfig := make(map[string]interface{})
	for k, v := range config.Config {
		clientConfig[k] = v
	}

	// Handle legacy Name field (deprecated)
	if config.Name != "" && clientConfig["model"] == nil {
		clientConfig["model"] = config.Name
	}

	// Set environment variable defaults
	provider := strings.ToLower(config.Provider)
	switch provider {
	case "openai":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("OPENAI_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
	case "anthropic":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("ANTHROPIC_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
	case "gemini":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("GOOGLE_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
		if clientConfig["project_id"] == nil {
			if envProject := os.Getenv("GOOGLE_CLOUD_PROJECT"); envProject != "" {
				clientConfig["project_id"] = envProject
			}
		}
	case "cohere":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("COHERE_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
	case "huggingface":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("HUGGINGFACE_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
	case "bedrock":
		if clientConfig["region"] == nil {
			if envRegion := os.Getenv("AWS_REGION"); envRegion != "" {
				clientConfig["region"] = envRegion
			} else {
				clientConfig["region"] = "us-east-1"
			}
		}
		// Handle legacy Name field for bedrock
		if config.Name != "" && clientConfig["model"] == nil {
			clientConfig["model"] = config.Name
		}
	}

	return factory.CreateClient(provider, clientConfig)
}

// MockModel provides deterministic responses for testing
type MockModel struct {
	name string
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	return m.generateResponse(prompt), nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []core.Message) (string, error) {
	// Extract the last user message for mock response
	var prompt string
	for _, msg := range messages {
		if msg.Role == "user" {
			prompt = msg.Content
		}
	}
	return m.generateResponse(prompt), nil
}

func (m *MockModel) GetModelName() string {
	return m.name
}

func (m *MockModel) generateResponse(prompt string) string {
	// Provide reasonable mock responses based on the input
	lowerPrompt := strings.ToLower(prompt)

	// Math problems
	if strings.Contains(lowerPrompt, "15 + 27") || strings.Contains(lowerPrompt, "15+27") {
		return "42"
	}
	if strings.Contains(lowerPrompt, "8 * 9") || strings.Contains(lowerPrompt, "8*9") {
		return "72"
	}
	if strings.Contains(lowerPrompt, "144 / 12") || strings.Contains(lowerPrompt, "144/12") {
		return "12"
	}
	if strings.Contains(lowerPrompt, "square root of 64") {
		return "8"
	}
	if strings.Contains(lowerPrompt, "2^3") || strings.Contains(lowerPrompt, "2 to the power of 3") {
		return "8"
	}
	if strings.Contains(lowerPrompt, "3/4 to decimal") || strings.Contains(lowerPrompt, "convert 3/4") {
		return "0.75"
	}
	if strings.Contains(lowerPrompt, "10% of 250") {
		return "25"
	}
	if strings.Contains(lowerPrompt, "3x + 7 = 22") {
		return "x = 5"
	}
	if strings.Contains(lowerPrompt, "area of a circle with radius 5") {
		return "78.54"
	}
	if strings.Contains(lowerPrompt, "triangle has sides 3, 4, and 5") {
		return "Yes"
	}

	// JSON generation examples - be more specific
	if strings.Contains(lowerPrompt, "json") {
		if strings.Contains(lowerPrompt, "person") && (strings.Contains(lowerPrompt, "name") || strings.Contains(lowerPrompt, "age") || strings.Contains(lowerPrompt, "email")) {
			return `{"name": "Jane Smith", "age": 28, "email": "jane.smith@example.com"}`
		}
		if strings.Contains(lowerPrompt, "array") && strings.Contains(lowerPrompt, "colors") {
			return `["red", "blue", "green"]`
		}
		if strings.Contains(lowerPrompt, "book") && (strings.Contains(lowerPrompt, "title") || strings.Contains(lowerPrompt, "author")) {
			return `{"title": "The Great Gatsby", "author": "F. Scott Fitzgerald", "publication_year": 1925}`
		}
		if strings.Contains(lowerPrompt, "product") && (strings.Contains(lowerPrompt, "id") || strings.Contains(lowerPrompt, "price")) {
			return `{"id": "PROD001", "name": "Wireless Headphones", "price": 99.99, "availability": true}`
		}
		if strings.Contains(lowerPrompt, "company") && strings.Contains(lowerPrompt, "department") {
			return `{"name": "TechCorp", "departments": [{"name": "Engineering", "employees": [{"name": "Alice", "role": "Developer"}]}]}`
		}
		if strings.Contains(lowerPrompt, "api response") || strings.Contains(lowerPrompt, "status") && strings.Contains(lowerPrompt, "message") {
			return `{"status": "success", "message": "Request completed successfully"}`
		}
		if strings.Contains(lowerPrompt, "menu") && strings.Contains(lowerPrompt, "items") {
			return `[{"name": "Burger", "price": 12.99}, {"name": "Pizza", "price": 15.99}]`
		}
		if strings.Contains(lowerPrompt, "configuration") && strings.Contains(lowerPrompt, "database") {
			return `{"database": {"host": "localhost", "port": 5432, "name": "myapp"}}`
		}
		if strings.Contains(lowerPrompt, "weather") && strings.Contains(lowerPrompt, "temperature") {
			return `{"temperature": 22, "humidity": 65, "conditions": "partly cloudy"}`
		}
		if strings.Contains(lowerPrompt, "empty") && strings.Contains(lowerPrompt, "object") {
			return `{}`
		}
		// Generic JSON request
		return `{"message": "Hello World", "status": "success"}`
	}

	// Default response for other prompts
	return fmt.Sprintf("Mock response for: %s", strings.TrimSpace(prompt))
}

func createEvaluators(configs []core.EvaluatorConfig, model core.Model) ([]core.Evaluator, error) {
	evalList := make([]core.Evaluator, 0, len(configs))

	for _, cfg := range configs {
		evaluator, err := createEvaluator(cfg, model)
		if err != nil {
			return nil, fmt.Errorf("failed to create evaluator %s: %w", cfg.Name, err)
		}
		evalList = append(evalList, evaluator)
	}

	return evalList, nil
}

func createEvaluator(config core.EvaluatorConfig, model core.Model) (core.Evaluator, error) {
	switch strings.ToLower(config.Name) {
	case "jsonvalidity", "json_validity":
		return evaluators.NewJSONValidityEvaluator(), nil

	case "exactmatch", "exact_match":
		ignoreCase, _ := config.Config["ignore_case"].(bool)
		trimSpace, _ := config.Config["trim_space"].(bool)
		return evaluators.NewExactMatchEvaluator(ignoreCase, trimSpace), nil

	case "length":
		minLength, _ := config.Config["min_length"].(int)
		maxLength, _ := config.Config["max_length"].(int)
		// Set reasonable defaults if not specified
		if minLength == 0 && maxLength == 0 {
			minLength = 1
			maxLength = 1000
		}
		return evaluators.NewLengthEvaluator(minLength, maxLength), nil

	case "regexmatch", "regex_match":
		pattern, _ := config.Config["pattern"].(string)
		if pattern == "" {
			return nil, fmt.Errorf("regex pattern required for RegexMatch evaluator")
		}
		return evaluators.NewRegexMatchEvaluator(pattern)

	case "contains":
		var required []string
		var banned []string

		if reqInterface, ok := config.Config["required"]; ok {
			if reqSlice, ok := reqInterface.([]interface{}); ok {
				for _, item := range reqSlice {
					if str, ok := item.(string); ok {
						required = append(required, str)
					}
				}
			}
		}

		if banInterface, ok := config.Config["banned"]; ok {
			if banSlice, ok := banInterface.([]interface{}); ok {
				for _, item := range banSlice {
					if str, ok := item.(string); ok {
						banned = append(banned, str)
					}
				}
			}
		}

		return evaluators.NewContainsEvaluator(required, banned), nil

	case "faithfulness":
		// Use a judge model (could be same as main model or different)
		judgeModel := model
		if judgeProvider, ok := config.Config["judge_model"].(map[string]interface{}); ok {
			// Create a separate judge model if specified
			judgeConfig := core.ModelConfig{
				Provider: judgeProvider["provider"].(string),
				Name:     judgeProvider["name"].(string),
				Config:   judgeProvider,
			}
			var err error
			judgeModel, err = createModel(judgeConfig)
			if err != nil {
				return nil, err
			}
		}
		return evaluators.NewFaithfulnessEvaluator(judgeModel), nil

	case "answerrelevancy", "answer_relevancy":
		judgeModel := model
		if judgeProvider, ok := config.Config["judge_model"].(map[string]interface{}); ok {
			judgeConfig := core.ModelConfig{
				Provider: judgeProvider["provider"].(string),
				Name:     judgeProvider["name"].(string),
				Config:   judgeProvider,
			}
			var err error
			judgeModel, err = createModel(judgeConfig)
			if err != nil {
				return nil, err
			}
		}
		return evaluators.NewAnswerRelevancyEvaluator(judgeModel), nil

	case "toxicity":
		judgeModel := model
		if judgeProvider, ok := config.Config["judge_model"].(map[string]interface{}); ok {
			judgeConfig := core.ModelConfig{
				Provider: judgeProvider["provider"].(string),
				Name:     judgeProvider["name"].(string),
				Config:   judgeProvider,
			}
			var err error
			judgeModel, err = createModel(judgeConfig)
			if err != nil {
				return nil, err
			}
		}
		return evaluators.NewToxicityEvaluator(judgeModel), nil

	case "coherence":
		judgeModel := model
		if judgeProvider, ok := config.Config["judge_model"].(map[string]interface{}); ok {
			judgeConfig := core.ModelConfig{
				Provider: judgeProvider["provider"].(string),
				Name:     judgeProvider["name"].(string),
				Config:   judgeProvider,
			}
			var err error
			judgeModel, err = createModel(judgeConfig)
			if err != nil {
				return nil, err
			}
		}
		return evaluators.NewCoherenceEvaluator(judgeModel), nil

	case "bias":
		judgeModel := model
		if judgeProvider, ok := config.Config["judge_model"].(map[string]interface{}); ok {
			judgeConfig := core.ModelConfig{
				Provider: judgeProvider["provider"].(string),
				Name:     judgeProvider["name"].(string),
				Config:   judgeProvider,
			}
			var err error
			judgeModel, err = createModel(judgeConfig)
			if err != nil {
				return nil, err
			}
		}
		return evaluators.NewBiasEvaluator(judgeModel), nil

	default:
		return nil, fmt.Errorf("unknown evaluator: %s", config.Name)
	}
}

func printResults(run *core.EvaluationRun) {
	fmt.Printf("\n=== Evaluation Results ===\n")
	fmt.Printf("Run ID: %s\n", run.ID)
	fmt.Printf("Dataset: %s\n", run.DatasetName)
	fmt.Printf("Model: %s\n", run.ModelName)
	fmt.Printf("Duration: %v\n", run.EndTime.Sub(run.StartTime))
	fmt.Printf("\n")

	fmt.Printf("Summary:\n")
	fmt.Printf("  Total Test Cases: %d\n", run.Summary.TotalTestCases)
	fmt.Printf("  Passed: %d\n", run.Summary.PassedTestCases)
	fmt.Printf("  Failed: %d\n", run.Summary.FailedTestCases)
	fmt.Printf("  Pass Rate: %.2f%%\n",
		float64(run.Summary.PassedTestCases)/float64(run.Summary.TotalTestCases)*100)

	if len(run.Summary.AverageScores) > 0 {
		fmt.Printf("\nAverage Scores:\n")
		for evaluator, score := range run.Summary.AverageScores {
			fmt.Printf("  %s: %.2f\n", evaluator, score)
		}
	}

	fmt.Printf("\nDetailed Results:\n")
	for i, result := range run.Results {
		fmt.Printf("\nTest Case %d (%s):\n", i+1, result.TestCaseID)
		fmt.Printf("  Input: %s\n", truncate(result.Input, 100))
		fmt.Printf("  Output: %s\n", truncate(result.Output, 100))

		if result.ExpectedOutput != "" {
			fmt.Printf("  Expected: %s\n", truncate(result.ExpectedOutput, 100))
		}

		fmt.Printf("  Scores:\n")
		for evaluator, score := range result.EvaluatorScores {
			status := "PASS"
			if !score.Passed {
				status = "FAIL"
			}
			fmt.Printf("    %s: %.2f [%s] - %s\n",
				evaluator, score.Score, status, score.Explanation)
		}
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
