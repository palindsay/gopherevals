package concurrent

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopherevals/gopherevals/pkg/core"
	"github.com/gopherevals/gopherevals/pkg/evaluation"
	"github.com/gopherevals/gopherevals/pkg/logging"
)

// PipelineOptimizer optimizes evaluation pipeline performance
type PipelineOptimizer struct {
	config           *PipelineOptimizerConfig
	stages           []*PipelineStage
	dataChannels     []chan *PipelineData
	metrics          *PipelineMetrics
	logger           logging.Logger
	shutdown         chan struct{}
	wg               sync.WaitGroup
	bufferPool       *BufferPool
	scheduler        *PipelineScheduler
	loadBalancer     *PipelineLoadBalancer
	mu               sync.RWMutex
}

// PipelineOptimizerConfig configures pipeline optimization
type PipelineOptimizerConfig struct {
	StageCount             int           `json:"stage_count"`
	BufferSize             int           `json:"buffer_size"`
	WorkerCountPerStage    int           `json:"worker_count_per_stage"`
	EnableBackpressure     bool          `json:"enable_backpressure"`
	EnableAdaptiveScheduling bool        `json:"enable_adaptive_scheduling"`
	MaxLatency             time.Duration `json:"max_latency"`
	ThroughputTarget       float64       `json:"throughput_target"`
	EnablePipelining       bool          `json:"enable_pipelining"`
	PipelineDepth          int           `json:"pipeline_depth"`
	EnableBatching         bool          `json:"enable_batching"`
	BatchSize              int           `json:"batch_size"`
	BatchTimeout           time.Duration `json:"batch_timeout"`
	EnableCaching          bool          `json:"enable_caching"`
	CacheSize              int           `json:"cache_size"`
	CacheTTL               time.Duration `json:"cache_ttl"`
	MetricsInterval        time.Duration `json:"metrics_interval"`
}

// DefaultPipelineOptimizerConfig returns default configuration
func DefaultPipelineOptimizerConfig() *PipelineOptimizerConfig {
	return &PipelineOptimizerConfig{
		StageCount:             3,
		BufferSize:             1000,
		WorkerCountPerStage:    4,
		EnableBackpressure:     true,
		EnableAdaptiveScheduling: true,
		MaxLatency:             5 * time.Second,
		ThroughputTarget:       100.0,
		EnablePipelining:       true,
		PipelineDepth:          10,
		EnableBatching:         true,
		BatchSize:              20,
		BatchTimeout:           100 * time.Millisecond,
		EnableCaching:          true,
		CacheSize:              10000,
		CacheTTL:               10 * time.Minute,
		MetricsInterval:        5 * time.Second,
	}
}

// PipelineData represents data flowing through the pipeline
type PipelineData struct {
	ID           string                 `json:"id"`
	TestCase     *core.TestCase         `json:"test_case"`
	ModelOutput  string                 `json:"model_output"`
	Evaluators   []core.Evaluator       `json:"-"`
	Results      []*evaluation.EvaluationResult   `json:"results"`
	Stage        int                    `json:"stage"`
	Priority     int                    `json:"priority"`
	StartTime    time.Time              `json:"start_time"`
	StageStartTime time.Time            `json:"stage_start_time"`
	Metadata     map[string]interface{} `json:"metadata"`
	Context      context.Context        `json:"-"`
	ResultChan   chan *PipelineResult   `json:"-"`
}

// PipelineResult represents the final result from pipeline
type PipelineResult struct {
	ID              string                 `json:"id"`
	TestCase        *core.TestCase         `json:"test_case"`
	EvaluationResults []*evaluation.EvaluationResult `json:"evaluation_results"`
	TotalLatency    time.Duration          `json:"total_latency"`
	StageLatencies  []time.Duration        `json:"stage_latencies"`
	Error           error                  `json:"error,omitempty"`
	Metadata        map[string]interface{} `json:"metadata"`
	CompletedAt     time.Time              `json:"completed_at"`
}

// PipelineStage represents a stage in the pipeline
type PipelineStage struct {
	id             int
	name           string
	workers        []*PipelineWorker
	inputChannel   <-chan *PipelineData
	outputChannel  chan<- *PipelineData
	processor      StageProcessor
	metrics        *StageMetrics
	config         *StageConfig
	logger         logging.Logger
}

// StageConfig configures a pipeline stage
type StageConfig struct {
	WorkerCount     int           `json:"worker_count"`
	BufferSize      int           `json:"buffer_size"`
	Timeout         time.Duration `json:"timeout"`
	EnableRetries   bool          `json:"enable_retries"`
	MaxRetries      int           `json:"max_retries"`
	RetryDelay      time.Duration `json:"retry_delay"`
	EnableBatching  bool          `json:"enable_batching"`
	BatchSize       int           `json:"batch_size"`
}

// StageProcessor processes data in a pipeline stage
type StageProcessor interface {
	Process(ctx context.Context, data *PipelineData) error
	Name() string
}

// PipelineWorker processes data in a stage
type PipelineWorker struct {
	id          int
	stage       *PipelineStage
	inputChan   <-chan *PipelineData
	outputChan  chan<- *PipelineData
	metrics     *WorkerStageMetrics
	shutdown    chan struct{}
	logger      logging.Logger
}

// WorkerStageMetrics tracks metrics for a pipeline worker
type WorkerStageMetrics struct {
	ItemsProcessed   uint64        `json:"items_processed"`
	ItemsCompleted   uint64        `json:"items_completed"`
	ItemsFailed      uint64        `json:"items_failed"`
	AverageLatency   time.Duration `json:"average_latency"`
	LastActivity     time.Time     `json:"last_activity"`
	ErrorRate        float64       `json:"error_rate"`
	mu               sync.RWMutex
}

// StageMetrics tracks metrics for a pipeline stage
type StageMetrics struct {
	StageID           int           `json:"stage_id"`
	StageName         string        `json:"stage_name"`
	ItemsProcessed    uint64        `json:"items_processed"`
	ItemsCompleted    uint64        `json:"items_completed"`
	ItemsFailed       uint64        `json:"items_failed"`
	AverageLatency    time.Duration `json:"average_latency"`
	Throughput        float64       `json:"throughput"`
	Utilization       float64       `json:"utilization"`
	QueueLength       int           `json:"queue_length"`
	BackpressureEvents uint64       `json:"backpressure_events"`
	LastUpdate        time.Time     `json:"last_update"`
	mu                sync.RWMutex
}

// PipelineMetrics tracks overall pipeline metrics
type PipelineMetrics struct {
	TotalItems         uint64          `json:"total_items"`
	CompletedItems     uint64          `json:"completed_items"`
	FailedItems        uint64          `json:"failed_items"`
	AverageLatency     time.Duration   `json:"average_latency"`
	Throughput         float64         `json:"throughput"`
	PipelineUtilization float64        `json:"pipeline_utilization"`
	StageMetrics       []*StageMetrics `json:"stage_metrics"`
	BottleneckStage    int             `json:"bottleneck_stage"`
	LastOptimization   time.Time       `json:"last_optimization"`
	mu                 sync.RWMutex
}

// BufferPool manages reusable buffers
type BufferPool struct {
	buffers     chan []byte
	bufferSize  int
	maxBuffers  int
	allocations uint64
	reuses      uint64
	mu          sync.RWMutex
}

// PipelineScheduler schedules work across pipeline stages
type PipelineScheduler struct {
	strategy        string
	priorities      []int
	stageLoadings   []float64
	adaptiveMode    bool
	optimizationInterval time.Duration
	lastOptimization time.Time
	mu              sync.RWMutex
}

// PipelineLoadBalancer balances load across pipeline stages
type PipelineLoadBalancer struct {
	strategy      string
	stageWeights  []float64
	stageLatencies []time.Duration
	mu            sync.RWMutex
}

// Stage processors

// PreprocessingStage handles input preprocessing
type PreprocessingStage struct {
	name   string
	logger logging.Logger
}

// EvaluationStage handles model evaluation
type EvaluationStage struct {
	name       string
	evaluators []core.Evaluator
	logger     logging.Logger
}

// PostprocessingStage handles result aggregation
type PostprocessingStage struct {
	name   string
	logger logging.Logger
}

// NewPipelineOptimizer creates a new pipeline optimizer
func NewPipelineOptimizer(config *PipelineOptimizerConfig) *PipelineOptimizer {
	if config == nil {
		config = DefaultPipelineOptimizerConfig()
	}

	optimizer := &PipelineOptimizer{
		config:       config,
		stages:       make([]*PipelineStage, config.StageCount),
		dataChannels: make([]chan *PipelineData, config.StageCount+1),
		metrics:      &PipelineMetrics{StageMetrics: make([]*StageMetrics, config.StageCount)},
		logger:       logging.GetGlobalLogger(),
		shutdown:     make(chan struct{}),
		bufferPool: &BufferPool{
			buffers:    make(chan []byte, 100),
			bufferSize: 4096,
			maxBuffers: 100,
		},
		scheduler: &PipelineScheduler{
			strategy:             "adaptive",
			priorities:           make([]int, config.StageCount),
			stageLoadings:        make([]float64, config.StageCount),
			adaptiveMode:         config.EnableAdaptiveScheduling,
			optimizationInterval: config.MetricsInterval,
		},
		loadBalancer: &PipelineLoadBalancer{
			strategy:       "weighted_round_robin",
			stageWeights:   make([]float64, config.StageCount),
			stageLatencies: make([]time.Duration, config.StageCount),
		},
	}

	// Initialize data channels
	for i := 0; i <= config.StageCount; i++ {
		optimizer.dataChannels[i] = make(chan *PipelineData, config.BufferSize)
	}

	// Initialize stages
	optimizer.initializeStages()

	// Start metrics collection
	optimizer.startMetricsCollection()

	return optimizer
}

// ProcessPipeline processes data through the optimized pipeline
func (po *PipelineOptimizer) ProcessPipeline(ctx context.Context, testCases []*core.TestCase, evaluators []core.Evaluator, modelOutputs []string) ([]*PipelineResult, error) {
	if len(testCases) != len(modelOutputs) {
		return nil, fmt.Errorf("mismatch between test cases (%d) and model outputs (%d)", len(testCases), len(modelOutputs))
	}

	results := make([]*PipelineResult, len(testCases))
	resultChans := make([]chan *PipelineResult, len(testCases))

	// Create pipeline data items
	for i, testCase := range testCases {
		resultChans[i] = make(chan *PipelineResult, 1)

		pipelineData := &PipelineData{
			ID:          fmt.Sprintf("pipeline_%d_%d", time.Now().Unix(), i),
			TestCase:    testCase,
			ModelOutput: modelOutputs[i],
			Evaluators:  evaluators,
			Results:     make([]*evaluation.EvaluationResult, 0, len(evaluators)),
			Stage:       0,
			Priority:    0,
			StartTime:   time.Now(),
			Metadata:    make(map[string]interface{}),
			Context:     ctx,
			ResultChan:  resultChans[i],
		}

		// Submit to pipeline
		select {
		case po.dataChannels[0] <- pipelineData:
			atomic.AddUint64(&po.metrics.TotalItems, 1)
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return nil, fmt.Errorf("pipeline input buffer is full")
		}
	}

	// Collect results
	var wg sync.WaitGroup
	var mu sync.Mutex
	errors := make([]error, 0)

	for i := range testCases {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			select {
			case result := <-resultChans[index]:
				mu.Lock()
				results[index] = result
				if result.Error != nil {
					errors = append(errors, result.Error)
				}
				mu.Unlock()

			case <-ctx.Done():
				mu.Lock()
				errors = append(errors, ctx.Err())
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if len(errors) > 0 {
		return results, fmt.Errorf("pipeline processing completed with %d errors: %v", len(errors), errors[0])
	}

	return results, nil
}

func (po *PipelineOptimizer) initializeStages() {
	// Initialize preprocessing stage
	po.stages[0] = po.createStage(0, "preprocessing", &PreprocessingStage{
		name:   "preprocessing",
		logger: po.logger,
	})

	// Initialize evaluation stage
	po.stages[1] = po.createStage(1, "evaluation", &EvaluationStage{
		name:   "evaluation",
		logger: po.logger,
	})

	// Initialize postprocessing stage
	if po.config.StageCount > 2 {
		po.stages[2] = po.createStage(2, "postprocessing", &PostprocessingStage{
			name:   "postprocessing",
			logger: po.logger,
		})
	}

	// Start all stages
	for _, stage := range po.stages {
		po.wg.Add(1)
		go po.runStage(stage)
	}

	po.logger.WithField("stage_count", len(po.stages)).Info("Initialized pipeline stages")
}

func (po *PipelineOptimizer) createStage(id int, name string, processor StageProcessor) *PipelineStage {
	stageConfig := &StageConfig{
		WorkerCount:    po.config.WorkerCountPerStage,
		BufferSize:     po.config.BufferSize,
		Timeout:        po.config.MaxLatency,
		EnableRetries:  true,
		MaxRetries:     3,
		RetryDelay:     time.Second,
		EnableBatching: po.config.EnableBatching,
		BatchSize:      po.config.BatchSize,
	}

	stage := &PipelineStage{
		id:            id,
		name:          name,
		inputChannel:  po.dataChannels[id],
		outputChannel: po.dataChannels[id+1],
		processor:     processor,
		config:        stageConfig,
		logger:        po.logger.WithField("stage", name),
		metrics: &StageMetrics{
			StageID:   id,
			StageName: name,
		},
	}

	// Initialize stage metrics
	po.metrics.StageMetrics[id] = stage.metrics

	return stage
}

func (po *PipelineOptimizer) runStage(stage *PipelineStage) {
	defer po.wg.Done()

	// Start stage workers
	stage.workers = make([]*PipelineWorker, stage.config.WorkerCount)
	for i := 0; i < stage.config.WorkerCount; i++ {
		worker := &PipelineWorker{
			id:         i,
			stage:      stage,
			inputChan:  stage.inputChannel,
			outputChan: stage.outputChannel,
			metrics:    &WorkerStageMetrics{},
			shutdown:   make(chan struct{}),
			logger:     stage.logger.WithField("worker", i),
		}

		stage.workers[i] = worker
		go worker.run()
	}

	// Wait for shutdown
	<-po.shutdown

	// Shutdown workers
	for _, worker := range stage.workers {
		close(worker.shutdown)
	}
}

func (pw *PipelineWorker) run() {
	for {
		select {
		case <-pw.shutdown:
			return

		case data := <-pw.inputChan:
			pw.processData(data)

		default:
			// Brief sleep to prevent busy waiting
			time.Sleep(time.Millisecond)
		}
	}
}

func (pw *PipelineWorker) processData(data *PipelineData) {
	startTime := time.Now()
	data.StageStartTime = startTime

	// Update worker metrics
	pw.metrics.mu.Lock()
	pw.metrics.ItemsProcessed++
	pw.metrics.LastActivity = startTime
	pw.metrics.mu.Unlock()

	// Process with timeout
	ctx, cancel := context.WithTimeout(data.Context, pw.stage.config.Timeout)
	defer cancel()

	// Perform processing
	err := pw.stage.processor.Process(ctx, data)
	if err != nil {
		pw.handleProcessingError(data, err)
		return
	}

	// Update stage and advance to next stage
	data.Stage++
	duration := time.Since(startTime)

	// Update latency metrics
	pw.updateLatencyMetrics(duration)

	// Update stage metrics
	pw.stage.metrics.mu.Lock()
	pw.stage.metrics.ItemsCompleted++
	pw.stage.metrics.mu.Unlock()

	pw.metrics.mu.Lock()
	pw.metrics.ItemsCompleted++
	pw.metrics.mu.Unlock()

	// Send to next stage or complete pipeline
	if data.Stage >= 3 { // Assuming 3 stages for now
		// Pipeline complete
		result := &PipelineResult{
			ID:                data.ID,
			TestCase:          data.TestCase,
			EvaluationResults: data.Results,
			TotalLatency:      time.Since(data.StartTime),
			CompletedAt:       time.Now(),
			Metadata:          data.Metadata,
		}

		select {
		case data.ResultChan <- result:
			atomic.AddUint64(&pw.stage.metrics.ItemsCompleted, 1)
		default:
			pw.logger.Warn("Result channel full, dropping result")
		}
	} else {
		// Send to next stage
		select {
		case pw.outputChan <- data:
		default:
			// Handle backpressure
			atomic.AddUint64(&pw.stage.metrics.BackpressureEvents, 1)
			pw.logger.WithField("data_id", data.ID).Warn("Next stage buffer full, applying backpressure")
		}
	}
}

func (pw *PipelineWorker) handleProcessingError(data *PipelineData, err error) {
	pw.metrics.mu.Lock()
	pw.metrics.ItemsFailed++
	pw.metrics.mu.Unlock()

	pw.stage.metrics.mu.Lock()
	pw.stage.metrics.ItemsFailed++
	pw.stage.metrics.mu.Unlock()

	// Send error result
	result := &PipelineResult{
		ID:           data.ID,
		TestCase:     data.TestCase,
		TotalLatency: time.Since(data.StartTime),
		Error:        err,
		CompletedAt:  time.Now(),
		Metadata:     data.Metadata,
	}

	select {
	case data.ResultChan <- result:
	default:
		pw.logger.WithError(err).Warn("Failed to send error result")
	}
}

func (pw *PipelineWorker) updateLatencyMetrics(duration time.Duration) {
	pw.metrics.mu.Lock()
	defer pw.metrics.mu.Unlock()

	if pw.metrics.AverageLatency == 0 {
		pw.metrics.AverageLatency = duration
	} else {
		// Exponential moving average
		alpha := 0.1
		pw.metrics.AverageLatency = time.Duration(
			float64(pw.metrics.AverageLatency)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

// Stage processor implementations

func (ps *PreprocessingStage) Process(ctx context.Context, data *PipelineData) error {
	// Preprocessing logic
	data.Metadata["preprocessing_time"] = time.Now()
	data.Metadata["input_length"] = len(data.TestCase.Input)
	data.Metadata["output_length"] = len(data.ModelOutput)

	// Add any preprocessing steps here
	return nil
}

func (ps *PreprocessingStage) Name() string {
	return ps.name
}

func (es *EvaluationStage) Process(ctx context.Context, data *PipelineData) error {
	// Perform evaluations
	for _, evaluator := range data.Evaluators {
		// Convert string context to map if needed
	var contextData map[string]interface{}
	if data.TestCase.Context != nil {
		contextData = data.TestCase.Context
	} else {
		contextData = make(map[string]interface{})
	}
	
	result, err := evaluator.Evaluate(ctx, data.TestCase.Input, data.ModelOutput, data.TestCase.ExpectedOutput, contextData)
		if err != nil {
			return fmt.Errorf("evaluation failed with %s: %w", evaluator.Name(), err)
		}

		data.Results = append(data.Results, &result)
	}

	data.Metadata["evaluation_count"] = len(data.Results)
	return nil
}

func (es *EvaluationStage) Name() string {
	return es.name
}

func (ps *PostprocessingStage) Process(ctx context.Context, data *PipelineData) error {
	// Postprocessing logic
	data.Metadata["postprocessing_time"] = time.Now()
	data.Metadata["results_processed"] = len(data.Results)

	// Calculate aggregate metrics
	if len(data.Results) > 0 {
		totalScore := 0.0
		for _, result := range data.Results {
			totalScore += result.Score
		}
		data.Metadata["average_score"] = totalScore / float64(len(data.Results))
	}

	return nil
}

func (ps *PostprocessingStage) Name() string {
	return ps.name
}

func (po *PipelineOptimizer) startMetricsCollection() {
	go func() {
		ticker := time.NewTicker(po.config.MetricsInterval)
		defer ticker.Stop()

		for {
			select {
			case <-po.shutdown:
				return
			case <-ticker.C:
				po.updatePipelineMetrics()
				po.optimizePipeline()
			}
		}
	}()
}

func (po *PipelineOptimizer) updatePipelineMetrics() {
	po.metrics.mu.Lock()
	defer po.metrics.mu.Unlock()

	totalLatency := time.Duration(0)
	totalThroughput := 0.0
	totalUtilization := 0.0

	for _, stageMetrics := range po.metrics.StageMetrics {
		stageMetrics.mu.RLock()
		totalLatency += stageMetrics.AverageLatency
		totalThroughput += stageMetrics.Throughput
		totalUtilization += stageMetrics.Utilization
		stageMetrics.mu.RUnlock()
	}

	po.metrics.AverageLatency = totalLatency / time.Duration(len(po.metrics.StageMetrics))
	po.metrics.Throughput = totalThroughput
	po.metrics.PipelineUtilization = totalUtilization / float64(len(po.metrics.StageMetrics))

	// Identify bottleneck stage
	bottleneckStage := 0
	maxLatency := time.Duration(0)

	for i, stageMetrics := range po.metrics.StageMetrics {
		stageMetrics.mu.RLock()
		if stageMetrics.AverageLatency > maxLatency {
			maxLatency = stageMetrics.AverageLatency
			bottleneckStage = i
		}
		stageMetrics.mu.RUnlock()
	}

	po.metrics.BottleneckStage = bottleneckStage
}

func (po *PipelineOptimizer) optimizePipeline() {
	if !po.config.EnableAdaptiveScheduling {
		return
	}

	po.scheduler.mu.Lock()
	defer po.scheduler.mu.Unlock()

	if time.Since(po.scheduler.lastOptimization) < po.scheduler.optimizationInterval {
		return
	}

	// Analyze stage performance and adjust
	bottleneckStage := po.metrics.BottleneckStage
	if bottleneckStage >= 0 && bottleneckStage < len(po.stages) {
		stage := po.stages[bottleneckStage]

		// Add more workers to bottleneck stage if needed
		if stage.metrics.Utilization > 0.8 && len(stage.workers) < po.config.WorkerCountPerStage*2 {
			po.addWorkerToStage(stage)
		}
	}

	po.scheduler.lastOptimization = time.Now()
}

func (po *PipelineOptimizer) addWorkerToStage(stage *PipelineStage) {
	workerID := len(stage.workers)
	worker := &PipelineWorker{
		id:         workerID,
		stage:      stage,
		inputChan:  stage.inputChannel,
		outputChan: stage.outputChannel,
		metrics:    &WorkerStageMetrics{},
		shutdown:   make(chan struct{}),
		logger:     stage.logger.WithField("worker", workerID),
	}

	stage.workers = append(stage.workers, worker)
	go worker.run()

	po.logger.WithFields(logging.Fields{
		"stage":     stage.name,
		"worker_id": workerID,
	}).Info("Added worker to bottleneck stage")
}

// GetMetrics returns pipeline metrics
func (po *PipelineOptimizer) GetMetrics() *PipelineMetrics {
	po.metrics.mu.RLock()
	defer po.metrics.mu.RUnlock()

	stageMetrics := make([]*StageMetrics, len(po.metrics.StageMetrics))
	for i, sm := range po.metrics.StageMetrics {
		sm.mu.RLock()
		stageMetrics[i] = &StageMetrics{
			StageID:            sm.StageID,
			StageName:          sm.StageName,
			ItemsProcessed:     sm.ItemsProcessed,
			ItemsCompleted:     sm.ItemsCompleted,
			ItemsFailed:        sm.ItemsFailed,
			AverageLatency:     sm.AverageLatency,
			Throughput:         sm.Throughput,
			Utilization:        sm.Utilization,
			QueueLength:        sm.QueueLength,
			BackpressureEvents: sm.BackpressureEvents,
			LastUpdate:         sm.LastUpdate,
		}
		sm.mu.RUnlock()
	}

	return &PipelineMetrics{
		TotalItems:          po.metrics.TotalItems,
		CompletedItems:      po.metrics.CompletedItems,
		FailedItems:         po.metrics.FailedItems,
		AverageLatency:      po.metrics.AverageLatency,
		Throughput:          po.metrics.Throughput,
		PipelineUtilization: po.metrics.PipelineUtilization,
		StageMetrics:        stageMetrics,
		BottleneckStage:     po.metrics.BottleneckStage,
		LastOptimization:    po.metrics.LastOptimization,
	}
}

// Shutdown gracefully shuts down the pipeline optimizer
func (po *PipelineOptimizer) Shutdown(ctx context.Context) error {
	po.logger.Info("Shutting down pipeline optimizer")

	// Signal shutdown
	close(po.shutdown)

	// Wait for stages to complete
	done := make(chan struct{})
	go func() {
		po.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		po.logger.Info("Pipeline optimizer shutdown completed")
		return nil
	case <-ctx.Done():
		po.logger.Warn("Pipeline optimizer shutdown timed out")
		return ctx.Err()
	}
}