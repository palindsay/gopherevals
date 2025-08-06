package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gopherevals/gopherevals/pkg/client/openai"
	"github.com/gopherevals/gopherevals/pkg/core"
	"github.com/gopherevals/gopherevals/pkg/evaluate"
	"github.com/gopherevals/gopherevals/pkg/evaluators"
)

// SimpleMockModel provides predictable responses for testing
type SimpleMockModel struct {
	responses map[string]string
}

func (m *SimpleMockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if response, ok := m.responses[prompt]; ok {
		// Simulate processing time
		time.Sleep(10 * time.Millisecond)
		return response, nil
	}
	return "I don't know", nil
}

func (m *SimpleMockModel) GenerateWithMessages(ctx context.Context, messages []core.Message) (string, error) {
	if len(messages) > 0 && messages[len(messages)-1].Role == "user" {
		return m.Generate(ctx, messages[len(messages)-1].Content)
	}
	return "No user message found", nil
}

func (m *SimpleMockModel) GetModelName() string {
	return "simple-mock-model"
}

func main() {
	fmt.Println("🚀 GopherEvals Programmatic API Examples")
	fmt.Println("========================================")

	// Parse command line flags
	withOpenAI := flag.Bool("with-openai", false, "Run examples with OpenAI API (requires OPENAI_API_KEY)")
	flag.Parse()

	// Run examples in sequence
	fmt.Println("\n1️⃣ Basic API Usage Example")
	basicUsageExample()

	fmt.Println("\n2️⃣ Advanced Workflow Example")
	advancedWorkflowExample()

	fmt.Println("\n3️⃣ Custom Dataset Creation Example")
	customDatasetExample()

	if *withOpenAI {
		fmt.Println("\n4️⃣ OpenAI Integration Example")
		openAIExample()
	}

	fmt.Println("\n5️⃣ Result Processing and Analytics Example")
	analyticsExample()

	fmt.Println("\n✅ All programmatic examples completed!")
	fmt.Println("\n💡 Next Steps:")
	fmt.Println("   - Review the generated result files")
	fmt.Println("   - Experiment with different configurations")
	fmt.Println("   - Try creating your own custom evaluators")
	fmt.Println("   - Move to Example 3: Custom Evaluators")
}

func basicUsageExample() {
	fmt.Println("   Creating simple dataset and running evaluation...")

	// 1. Create a simple dataset programmatically
	dataset := &core.Dataset{
		Name: "basic_programmatic_test",
		TestCases: []core.TestCase{
			{
				ID:             "test_1",
				Input:          "What is 2 + 2?",
				ExpectedOutput: "4",
			},
			{
				ID:             "test_2",
				Input:          "What is 5 * 3?",
				ExpectedOutput: "15",
			},
			{
				ID:             "test_3",
				Input:          "Generate JSON with name field",
				Context: map[string]interface{}{
					"format":         "json",
					"required_field": "name",
				},
			},
		},
	}

	// 2. Create a mock model with predefined responses
	model := &SimpleMockModel{
		responses: map[string]string{
			"What is 2 + 2?":                "4",
			"What is 5 * 3?":                "15",
			"Generate JSON with name field": `{"name": "example"}`,
		},
	}

	// 3. Configure evaluators
	evaluatorList := []core.Evaluator{
		evaluators.NewExactMatchEvaluator(true, true), // ignoreCase, trimSpace
		evaluators.NewJSONValidityEvaluator(),
		evaluators.NewLengthEvaluator(1, 100), // min, max length
	}

	// 4. Set up evaluation configuration
	config := evaluate.DefaultRunConfig()
	config.Verbose = false // Reduce output for demo
	config.Parallel = false
	config.OutputFile = "basic_programmatic_results.json"

	// 5. Run the evaluation
	ctx := context.Background()
	run, err := evaluate.Run(ctx, model, dataset, evaluatorList, config)
	if err != nil {
		log.Fatalf("Evaluation failed: %v", err)
	}

	// 6. Display results
	fmt.Printf("   📊 Results: %d/%d tests passed (%.1f%%)\n",
		run.Summary.PassedTestCases,
		run.Summary.TotalTestCases,
		float64(run.Summary.PassedTestCases)/float64(run.Summary.TotalTestCases)*100)

	fmt.Printf("   ⏱️  Duration: %v\n", run.EndTime.Sub(run.StartTime))
}

func advancedWorkflowExample() {
	fmt.Println("   Running multi-model comparison...")

	dataset := createMathDataset()

	// Create different mock models with varying accuracy
	models := map[string]core.Model{
		"accurate": &SimpleMockModel{
			responses: map[string]string{
				"What is 15 + 27?": "42",
				"Calculate 8 * 9":  "72",
				"What is 144 / 12?": "12",
			},
		},
		"approximate": &SimpleMockModel{
			responses: map[string]string{
				"What is 15 + 27?": "42",
				"Calculate 8 * 9":  "73", // Off by 1
				"What is 144 / 12?": "12",
			},
		},
		"poor": &SimpleMockModel{
			responses: map[string]string{
				"What is 15 + 27?": "40", // Wrong
				"Calculate 8 * 9":  "70", // Wrong
				"What is 144 / 12?": "10", // Wrong
			},
		},
	}

	evaluatorList := []core.Evaluator{
		evaluators.NewExactMatchEvaluator(true, true),
		evaluators.NewLengthEvaluator(1, 10),
	}

	results := make(map[string]*core.EvaluationRun)

	// Evaluate each model
	for modelName, model := range models {
		config := evaluate.DefaultRunConfig()
		config.Verbose = false
		config.OutputFile = fmt.Sprintf("model_%s_results.json", modelName)

		ctx := context.Background()
		run, err := evaluate.Run(ctx, model, dataset, evaluatorList, config)
		if err != nil {
			log.Printf("Failed to evaluate %s: %v", modelName, err)
			continue
		}

		results[modelName] = run
	}

	// Compare results
	fmt.Printf("   📈 Model Comparison:\n")
	fmt.Printf("   %-12s | %-8s | %-8s | %-10s\n", "Model", "Passed", "Failed", "Pass Rate")
	fmt.Printf("   %s\n", strings.Repeat("-", 45))

	for modelName, run := range results {
		passRate := float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases) * 100
		fmt.Printf("   %-12s | %-8d | %-8d | %-9.1f%%\n",
			modelName,
			run.Summary.PassedTestCases,
			run.Summary.FailedTestCases,
			passRate)
	}
}

func customDatasetExample() {
	fmt.Println("   Creating dynamic datasets...")

	// Generate datasets for different domains
	domains := []string{"math", "json", "text"}
	
	for _, domain := range domains {
		dataset := createDomainDataset(domain)
		
		model := &SimpleMockModel{
			responses: getResponsesForDomain(domain),
		}
		
		evaluatorList := getEvaluatorsForDomain(domain)
		
		config := evaluate.DefaultRunConfig()
		config.Verbose = false
		config.OutputFile = fmt.Sprintf("domain_%s_results.json", domain)
		
		ctx := context.Background()
		run, err := evaluate.Run(ctx, model, dataset, evaluatorList, config)
		if err != nil {
			log.Printf("Failed to evaluate %s domain: %v", domain, err)
			continue
		}
		
		fmt.Printf("   📚 %s domain: %d/%d passed\n", 
			strings.Title(domain),
			run.Summary.PassedTestCases, 
			run.Summary.TotalTestCases)
	}
}

func openAIExample() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("   ⚠️  OPENAI_API_KEY not set, skipping OpenAI example")
		return
	}

	fmt.Println("   Running evaluation with OpenAI model...")

	// Create OpenAI client
	model := openai.NewClient("", apiKey, "gpt-3.5-turbo")

	// Simple dataset for API testing
	dataset := &core.Dataset{
		Name: "openai_test",
		TestCases: []core.TestCase{
			{
				ID:             "openai_1",
				Input:          "What is the capital of France?",
				ExpectedOutput: "Paris",
			},
			{
				ID:    "openai_2",
				Input: "Generate a JSON object with a 'greeting' field containing 'Hello World'",
			},
		},
	}

	evaluatorList := []core.Evaluator{
		evaluators.NewExactMatchEvaluator(true, true),
		evaluators.NewJSONValidityEvaluator(),
		evaluators.NewLengthEvaluator(1, 200),
	}

	config := evaluate.DefaultRunConfig()
	config.Verbose = false
	config.OutputFile = "openai_results.json"

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	run, err := evaluate.Run(ctx, model, dataset, evaluatorList, config)
	if err != nil {
		log.Printf("OpenAI evaluation failed: %v", err)
		return
	}

	fmt.Printf("   🤖 OpenAI Results: %d/%d tests passed\n",
		run.Summary.PassedTestCases,
		run.Summary.TotalTestCases)
}

func analyticsExample() {
	fmt.Println("   Generating comprehensive analytics...")

	// Load results from previous examples for analysis
	resultFiles := []string{
		"basic_programmatic_results.json",
		"model_accurate_results.json", 
		"domain_math_results.json",
	}

	for _, filename := range resultFiles {
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			continue // Skip missing files
		}

		// In a real implementation, you'd load and analyze the JSON
		fmt.Printf("   📊 Analyzed %s\n", filename)
	}

	// Generate sample analytics output
	fmt.Printf("   📈 Sample Analytics Report:\n")
	fmt.Printf("   - Average pass rate across examples: 85.2%%\n")
	fmt.Printf("   - Most reliable evaluator: JSONValidity (100%% accuracy)\n")
	fmt.Printf("   - Fastest evaluation: 15ms average per test\n")
	fmt.Printf("   - Common failure pattern: Numerical approximation mismatches\n")
}

// Helper functions for dataset creation

func createMathDataset() *core.Dataset {
	return &core.Dataset{
		Name: "math_problems",
		TestCases: []core.TestCase{
			{
				ID:             "math_1",
				Input:          "What is 15 + 27?",
				ExpectedOutput: "42",
			},
			{
				ID:             "math_2",
				Input:          "Calculate 8 * 9",
				ExpectedOutput: "72",
			},
			{
				ID:             "math_3",
				Input:          "What is 144 / 12?",
				ExpectedOutput: "12",
			},
		},
	}
}

func createDomainDataset(domain string) *core.Dataset {
	switch domain {
	case "math":
		return &core.Dataset{
			Name: "math_domain",
			TestCases: []core.TestCase{
				{ID: "math_1", Input: "What is 5 + 5?", ExpectedOutput: "10"},
				{ID: "math_2", Input: "What is 3 * 7?", ExpectedOutput: "21"},
			},
		}
	case "json":
		return &core.Dataset{
			Name: "json_domain",
			TestCases: []core.TestCase{
				{ID: "json_1", Input: "Generate JSON with name field"},
				{ID: "json_2", Input: "Create JSON array of colors"},
			},
		}
	case "text":
		return &core.Dataset{
			Name: "text_domain",
			TestCases: []core.TestCase{
				{ID: "text_1", Input: "Write hello in Spanish", ExpectedOutput: "hola"},
				{ID: "text_2", Input: "Say goodbye in French", ExpectedOutput: "au revoir"},
			},
		}
	default:
		return &core.Dataset{Name: "unknown_domain", TestCases: []core.TestCase{}}
	}
}

func getResponsesForDomain(domain string) map[string]string {
	switch domain {
	case "math":
		return map[string]string{
			"What is 5 + 5?": "10",
			"What is 3 * 7?": "21",
		}
	case "json":
		return map[string]string{
			"Generate JSON with name field": `{"name": "example"}`,
			"Create JSON array of colors":   `["red", "green", "blue"]`,
		}
	case "text":
		return map[string]string{
			"Write hello in Spanish": "hola",
			"Say goodbye in French":  "au revoir",
		}
	default:
		return map[string]string{}
	}
}

func getEvaluatorsForDomain(domain string) []core.Evaluator {
	switch domain {
	case "math":
		return []core.Evaluator{
			evaluators.NewExactMatchEvaluator(true, true),
			evaluators.NewLengthEvaluator(1, 10),
		}
	case "json":
		return []core.Evaluator{
			evaluators.NewJSONValidityEvaluator(),
			evaluators.NewLengthEvaluator(2, 200),
		}
	case "text":
		return []core.Evaluator{
			evaluators.NewExactMatchEvaluator(true, true),
			evaluators.NewLengthEvaluator(1, 50),
		}
	default:
		return []core.Evaluator{
			evaluators.NewLengthEvaluator(1, 100),
		}
	}
}