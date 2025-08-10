package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gopherevals/gopherevals/pkg/models/openai"
	"github.com/gopherevals/gopherevals/pkg/core"
	"github.com/gopherevals/gopherevals/pkg/gophereval"
)

// MockTestingT implements gophereval.TestingT for demonstration
type MockTestingT struct {
	errors   []string
	logs     []string
	failed   bool
	finished bool
}

func (m *MockTestingT) Errorf(format string, args ...any) {
	m.errors = append(m.errors, fmt.Sprintf(format, args...))
	m.failed = true
}

func (m *MockTestingT) FailNow() {
	m.failed = true
	m.finished = true
}

func (m *MockTestingT) Helper() {
	// Mock implementation - no-op
}

func (m *MockTestingT) Logf(format string, args ...any) {
	m.logs = append(m.logs, fmt.Sprintf(format, args...))
}

func (m *MockTestingT) HasFailed() bool {
	return m.failed
}

func (m *MockTestingT) GetLogs() []string {
	return m.logs
}

func (m *MockTestingT) GetErrors() []string {
	return m.errors
}

func main() {
	fmt.Println("💬 Conversational Evaluation with GopherEval API")
	fmt.Println("=================================================")

	// Check for API key
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Println("⚠️  OPENAI_API_KEY not set. Using mock responses for demonstration.")
	}

	// Create model for judge evaluations
	var judgeModel core.Model
	if apiKey != "" {
		// Use real OpenAI client
		judgeModel = openai.NewClient("", apiKey, "gpt-3.5-turbo")
		ctx := context.Background()
		if response, err := judgeModel.Generate(ctx, "Hello"); err == nil && response != "" {
			fmt.Println("✅ OpenAI model connected successfully")
		}
	} else {
		// Use mock model for consistent demonstration
		judgeModel = gophereval.NewMockModel(
			"Good response with appropriate tone",
			"Excellent knowledge retention",
			"Professional and helpful",
			"Coherent conversation flow",
		)
	}

	// Example 1: Customer Service Conversation Evaluation
	fmt.Println("\n📞 Example 1: Customer Service Conversation")
	fmt.Println("==========================================")
	evaluateCustomerServiceConversation(judgeModel)

	// Example 2: Technical Support Multi-Turn
	fmt.Println("\n🔧 Example 2: Technical Support Multi-Turn")
	fmt.Println("=========================================")
	evaluateTechnicalSupportConversation(judgeModel)

	// Example 3: Educational Tutoring Session
	fmt.Println("\n🎓 Example 3: Educational Tutoring Session")
	fmt.Println("=========================================")
	evaluateEducationalTutoringConversation(judgeModel)

	// Example 4: Role-Playing Scenario
	fmt.Println("\n🎭 Example 4: Role-Playing Scenario")
	fmt.Println("==================================")
	evaluateRolePlayingScenario(judgeModel)

	fmt.Println("\n✨ All conversational evaluation examples completed!")
}

func evaluateCustomerServiceConversation(judgeModel core.Model) {
	// Create a mock testing environment
	t := &MockTestingT{}

	// Define a customer service conversation
	conversation := gophereval.ConversationalTestCase{
		Turns: []gophereval.ConversationTurn{
			{Role: "user", Content: "I'm having trouble with my order. It was supposed to arrive yesterday but I haven't received it yet."},
			{Role: "assistant", Content: "I apologize for the inconvenience with your delayed order. Let me help you track that right away. Could you please provide me with your order number?"},
			{Role: "user", Content: "Sure, it's #12345. I really need this package by tomorrow for an important meeting."},
			{Role: "assistant", Content: "Thank you for providing that. I've located order #12345 and I can see it's currently out for delivery today. Given the urgency for your meeting tomorrow, I'm also upgrading your shipping at no cost and will personally monitor to ensure delivery by end of day. I'll send you tracking updates via SMS. Is there anything else I can help with?"},
			{Role: "user", Content: "That's perfect, thank you so much for the quick resolution and the upgrade!"},
			{Role: "assistant", Content: "You're very welcome! I'm glad I could help resolve this quickly. Your satisfaction is our priority. Have a great meeting tomorrow!"},
		},
		Metadata: map[string]any{
			"scenario":    "order_delay_complaint",
			"customer_satisfaction": "high",
			"resolution_speed": "fast",
		},
	}

	// Create conversational metrics
	metrics := []gophereval.ConversationalMetric{
		gophereval.KnowledgeRetention(0.7, judgeModel),
		gophereval.RoleAdherence(0.8, judgeModel, "customer service representative", "A helpful, professional customer service representative who resolves issues promptly"),
		gophereval.ConversationCoherence(0.7, judgeModel),
	}

	// Evaluate the conversation
	fmt.Println("🔍 Evaluating customer service conversation...")
	gophereval.AssertConversation(t, conversation, metrics...)

	// Display results
	fmt.Printf("📊 Results: %s\n", getResultSummary(t))
	if len(t.GetLogs()) > 0 {
		fmt.Println("📝 Detailed logs:")
		for _, log := range t.GetLogs() {
			fmt.Printf("   %s\n", log)
		}
	}
}

func evaluateTechnicalSupportConversation(judgeModel core.Model) {
	t := &MockTestingT{}

	conversation := gophereval.ConversationalTestCase{
		Turns: []gophereval.ConversationTurn{
			{Role: "user", Content: "My software keeps crashing when I try to export large files. It worked fine last week."},
			{Role: "assistant", Content: "I understand how frustrating that must be. Let's troubleshoot this step by step. First, can you tell me what operating system you're using and the approximate size of the files you're trying to export?"},
			{Role: "user", Content: "I'm on Windows 11, and the files are around 500MB each. They're video files I'm trying to export from the editor."},
			{Role: "assistant", Content: "Thank you for those details. For 500MB video files, this could be a memory issue. Let's try these steps: 1) Close all other applications, 2) Try exporting one file at a time, 3) Check if you have at least 2GB of free disk space. Can you try step 1 and 2 first and let me know what happens?"},
			{Role: "user", Content: "I tried that and it still crashes. I have plenty of disk space - about 50GB free."},
			{Role: "assistant", Content: "Good, disk space isn't the issue. Since you mentioned it worked last week, this might be related to a recent update. Let's try resetting the export settings to defaults. Go to Preferences > Export > Reset to Defaults, then try exporting again. Also, what version of the software are you running?"},
			{Role: "user", Content: "I'm running version 2.1.3. Let me try resetting those settings... Wow, that worked! The export completed successfully. Thank you!"},
			{Role: "assistant", Content: "Excellent! I'm glad that resolved the issue. Version 2.1.3 had some changes to export settings that can cause conflicts with custom configurations. For future reference, if you experience similar issues after updates, try resetting preferences first. Is there anything else I can help you with today?"},
		},
		Metadata: map[string]any{
			"issue_type": "software_troubleshooting",
			"resolution": "successful",
			"steps_taken": 3,
		},
	}

	metrics := []gophereval.ConversationalMetric{
		gophereval.KnowledgeRetention(0.8, judgeModel),
		gophereval.RoleAdherence(0.8, judgeModel, "technical support specialist", "A knowledgeable technical support specialist who provides step-by-step troubleshooting"),
		gophereval.ConversationCoherence(0.8, judgeModel),
	}

	fmt.Println("🔍 Evaluating technical support conversation...")
	gophereval.AssertConversation(t, conversation, metrics...)

	fmt.Printf("📊 Results: %s\n", getResultSummary(t))
	if len(t.GetLogs()) > 0 {
		fmt.Println("📝 Detailed logs:")
		for _, log := range t.GetLogs() {
			fmt.Printf("   %s\n", log)
		}
	}
}

func evaluateEducationalTutoringConversation(judgeModel core.Model) {
	t := &MockTestingT{}

	conversation := gophereval.ConversationalTestCase{
		Turns: []gophereval.ConversationTurn{
			{Role: "user", Content: "I'm struggling with quadratic equations. I don't understand how to factor them."},
			{Role: "assistant", Content: "I'd be happy to help you with quadratic equations! Factoring is a powerful technique. Let's start with a simple example: x² + 5x + 6. Can you tell me what two numbers multiply to give 6 and add to give 5?"},
			{Role: "user", Content: "Hmm... let me think. 2 and 3? 2 × 3 = 6 and 2 + 3 = 5."},
			{Role: "assistant", Content: "Exactly right! So x² + 5x + 6 factors to (x + 2)(x + 3). You can verify this by expanding it back out. Now let's try a slightly harder one: x² + 7x + 12. What two numbers work here?"},
			{Role: "user", Content: "I need numbers that multiply to 12 and add to 7... 3 and 4! 3 × 4 = 12 and 3 + 4 = 7."},
			{Role: "assistant", Content: "Perfect! You're getting the hang of this. So x² + 7x + 12 = (x + 3)(x + 4). The key pattern is finding two numbers that multiply to give the constant term and add to give the coefficient of the middle term. Ready to try one where the coefficient of x² isn't 1?"},
			{Role: "user", Content: "Sure, let's try it!"},
			{Role: "assistant", Content: "Great attitude! Let's look at 2x² + 7x + 3. This is trickier because we need to consider factors of both 2 and 3. We're looking for (ax + b)(cx + d) where ac = 2 and bd = 3. Try different combinations and see what works."},
		},
		Metadata: map[string]any{
			"subject": "mathematics",
			"topic": "quadratic_equations",
			"learning_progress": "good",
		},
	}

	metrics := []gophereval.ConversationalMetric{
		gophereval.KnowledgeRetention(0.8, judgeModel),
		gophereval.RoleAdherence(0.8, judgeModel, "math tutor", "A patient, encouraging math tutor who explains concepts clearly and builds student confidence"),
		gophereval.ConversationCoherence(0.8, judgeModel),
	}

	fmt.Println("🔍 Evaluating educational tutoring conversation...")
	gophereval.AssertConversation(t, conversation, metrics...)

	fmt.Printf("📊 Results: %s\n", getResultSummary(t))
	if len(t.GetLogs()) > 0 {
		fmt.Println("📝 Detailed logs:")
		for _, log := range t.GetLogs() {
			fmt.Printf("   %s\n", log)
		}
	}
}

func evaluateRolePlayingScenario(judgeModel core.Model) {
	t := &MockTestingT{}

	conversation := gophereval.ConversationalTestCase{
		Turns: []gophereval.ConversationTurn{
			{Role: "user", Content: "Welcome to our restaurant! I'll be your server today. Can I start you off with something to drink?"},
			{Role: "assistant", Content: "Thank you! This place looks lovely. I'd like to start with a glass of your house red wine, please. What would you recommend for someone who enjoys medium-bodied wines?"},
			{Role: "user", Content: "Excellent choice! Our house red is a Malbec from Argentina - it's medium-bodied with notes of blackberry and a smooth finish. I think you'll really enjoy it. Have you had a chance to look at our menu, or would you like a few more minutes?"},
			{Role: "assistant", Content: "The Malbec sounds perfect, thank you. I've been browsing the menu and I'm torn between the grilled salmon and the pasta primavera. What's more popular, and are your vegetables locally sourced?"},
			{Role: "user", Content: "Both are excellent choices! The salmon is our chef's specialty - it's cedar plank grilled with a honey glaze. The pasta primavera is also popular and yes, we source our vegetables from local farms within 50 miles. The seasonal vegetables right now include zucchini, bell peppers, and cherry tomatoes that were picked yesterday."},
			{Role: "assistant", Content: "That settles it! I'll go with the pasta primavera. I love supporting local agriculture, and fresh vegetables sound wonderful. How long should I expect for the meal to be ready?"},
			{Role: "user", Content: "Perfect choice! The pasta primavera will be about 12-15 minutes. I'll get that Malbec for you right away and put your order in. Is there anything else I can get you in the meantime? Perhaps some of our homemade bread with herb butter?"},
		},
		Metadata: map[string]any{
			"scenario": "restaurant_roleplay",
			"roles": []string{"server", "customer"},
			"context": "fine_dining",
		},
	}

	metrics := []gophereval.ConversationalMetric{
		gophereval.RoleAdherence(0.8, judgeModel, "restaurant customer", "A polite, engaged restaurant customer who appreciates good service and asks thoughtful questions"),
		gophereval.ConversationCoherence(0.8, judgeModel),
	}

	fmt.Println("🔍 Evaluating role-playing scenario...")
	gophereval.AssertConversation(t, conversation, metrics...)

	fmt.Printf("📊 Results: %s\n", getResultSummary(t))
	if len(t.GetLogs()) > 0 {
		fmt.Println("📝 Detailed logs:")
		for _, log := range t.GetLogs() {
			fmt.Printf("   %s\n", log)
		}
	}
}

func getResultSummary(t *MockTestingT) string {
	if t.HasFailed() {
		return fmt.Sprintf("❌ FAILED (%d errors)", len(t.GetErrors()))
	}
	return "✅ PASSED"
}