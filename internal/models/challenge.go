package models

import (
	"time"

	"github.com/google/uuid"
)

type DifficultyLevel string

const (
	DifficultyBeginner     DifficultyLevel = "beginner"
	DifficultyIntermediate DifficultyLevel = "intermediate"
	DifficultyAdvanced     DifficultyLevel = "advanced"
	DifficultyExpert       DifficultyLevel = "expert"
	DifficultyMaster       DifficultyLevel = "master"
)

type ProgrammingLanguage string

const (
	LanguageGo         ProgrammingLanguage = "go"
	LanguagePython     ProgrammingLanguage = "python"
	LanguageJavaScript ProgrammingLanguage = "javascript"
	LanguageJava       ProgrammingLanguage = "java"
	LanguageRust       ProgrammingLanguage = "rust"
	LanguageC          ProgrammingLanguage = "c"
	LanguageCPP        ProgrammingLanguage = "cpp"
)

type ChallengeCategory string

const (
	CategoryAlgorithms   ChallengeCategory = "algorithms"
	CategoryDataStructures ChallengeCategory = "data_structures"
	CategoryWebDev       ChallengeCategory = "web_development"
	CategoryDatabases    ChallengeCategory = "databases"
	CategorySecurity     ChallengeCategory = "security"
	CategoryMath         ChallengeCategory = "math"
	CategoryGameDev      ChallengeCategory = "game_development"
)

type Challenge struct {
	ID          uuid.UUID           `json:"id" firestore:"id"`
	Title       string              `json:"title" firestore:"title"`
	Description string              `json:"description" firestore:"description"`
	Difficulty  DifficultyLevel     `json:"difficulty" firestore:"difficulty"`
	Category    ChallengeCategory   `json:"category" firestore:"category"`
	Languages   []ProgrammingLanguage `json:"languages" firestore:"languages"`
	CreatedAt   time.Time           `json:"created_at" firestore:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at" firestore:"updated_at"`

	// Challenge Content
	ProblemStatement string        `json:"problem_statement" firestore:"problem_statement"`
	Examples         []Example     `json:"examples" firestore:"examples"`
	Constraints      []string      `json:"constraints" firestore:"constraints"`
	TestCases        []TestCase    `json:"test_cases" firestore:"test_cases"`
	StarterCode      map[ProgrammingLanguage]string `json:"starter_code" firestore:"starter_code"`

	// Rewards
	BaseXP        int       `json:"base_xp" firestore:"base_xp"`
	BaseResources Resources `json:"base_resources" firestore:"base_resources"`
	BonusMultiplier float64 `json:"bonus_multiplier" firestore:"bonus_multiplier"`

	// Metadata
	EstimatedTime int    `json:"estimated_time" firestore:"estimated_time"` // minutes
	Tags          []string `json:"tags" firestore:"tags"`
	AuthorID      uuid.UUID `json:"author_id" firestore:"author_id"`
	IsActive      bool      `json:"is_active" firestore:"is_active"`
	SolutionCount int       `json:"solution_count" firestore:"solution_count"`
	SuccessRate   float64   `json:"success_rate" firestore:"success_rate"`
}

type Example struct {
	Input       string `json:"input" firestore:"input"`
	Output      string `json:"output" firestore:"output"`
	Explanation string `json:"explanation" firestore:"explanation"`
}

type TestCase struct {
	ID       uuid.UUID `json:"id" firestore:"id"`
	Input    string    `json:"input" firestore:"input"`
	Expected string    `json:"expected" firestore:"expected"`
	IsHidden bool      `json:"is_hidden" firestore:"is_hidden"`
	Points   int       `json:"points" firestore:"points"`
}

type ChallengeSubmission struct {
	ID          uuid.UUID           `json:"id" firestore:"id"`
	ChallengeID uuid.UUID           `json:"challenge_id" firestore:"challenge_id"`
	PlayerID    uuid.UUID           `json:"player_id" firestore:"player_id"`
	Language    ProgrammingLanguage `json:"language" firestore:"language"`
	Code        string              `json:"code" firestore:"code"`
	SubmittedAt time.Time           `json:"submitted_at" firestore:"submitted_at"`

	// Evaluation Results
	Status       SubmissionStatus `json:"status" firestore:"status"`
	Score        int              `json:"score" firestore:"score"`
	MaxScore     int              `json:"max_score" firestore:"max_score"`
	ExecutionTime int             `json:"execution_time" firestore:"execution_time"` // milliseconds
	MemoryUsage   int             `json:"memory_usage" firestore:"memory_usage"`     // KB

	// Test Results
	TestResults []TestResult `json:"test_results" firestore:"test_results"`

	// Rewards Earned
	XPEarned        int       `json:"xp_earned" firestore:"xp_earned"`
	ResourcesEarned Resources `json:"resources_earned" firestore:"resources_earned"`

	// Code Quality Metrics
	LinesOfCode     int     `json:"lines_of_code" firestore:"lines_of_code"`
	Complexity      int     `json:"complexity" firestore:"complexity"`
	CodeQualityScore float64 `json:"code_quality_score" firestore:"code_quality_score"`
}

type SubmissionStatus string

const (
	StatusPending   SubmissionStatus = "pending"
	StatusRunning   SubmissionStatus = "running"
	StatusAccepted  SubmissionStatus = "accepted"
	StatusWrong     SubmissionStatus = "wrong_answer"
	StatusTimeout   SubmissionStatus = "timeout"
	StatusError     SubmissionStatus = "runtime_error"
	StatusCompileError SubmissionStatus = "compile_error"
)

type TestResult struct {
	TestCaseID uuid.UUID        `json:"test_case_id" firestore:"test_case_id"`
	Status     SubmissionStatus `json:"status" firestore:"status"`
	Output     string           `json:"output" firestore:"output"`
	Expected   string           `json:"expected" firestore:"expected"`
	Runtime    int              `json:"runtime" firestore:"runtime"` // milliseconds
	Memory     int              `json:"memory" firestore:"memory"`   // KB
	Points     int              `json:"points" firestore:"points"`
}

func (d DifficultyLevel) GetXPMultiplier() float64 {
	switch d {
	case DifficultyBeginner:
		return 1.0
	case DifficultyIntermediate:
		return 1.5
	case DifficultyAdvanced:
		return 2.0
	case DifficultyExpert:
		return 3.0
	case DifficultyMaster:
		return 5.0
	default:
		return 1.0
	}
}

func (d DifficultyLevel) GetResourceMultiplier() float64 {
	switch d {
	case DifficultyBeginner:
		return 1.0
	case DifficultyIntermediate:
		return 1.2
	case DifficultyAdvanced:
		return 1.5
	case DifficultyExpert:
		return 2.0
	case DifficultyMaster:
		return 3.0
	default:
		return 1.0
	}
}