// Package quiz serves short, single-question multiple-choice checkpoints that
// gate "mark as done" on a learning-path step.
//
// Questions are deterministic for a given skill: the API generates a checkpoint
// once to show the question and regenerates it to verify the answer, never
// trusting options sent back by the client. Curated questions cover the common
// skills; everything else gets a question derived from the skill graph.
package quiz

import (
	"fmt"
	"strings"
)

// Question is the client-facing checkpoint: everything except the answer key.
type Question struct {
	SkillID   int      `json:"skill_id"`
	SkillName string   `json:"skill_name"`
	Prompt    string   `json:"prompt"`
	Options   []string `json:"options"`
}

// Checkpoint pairs a Question with its private answer key.
type Checkpoint struct {
	Question    Question
	Answer      int
	Explanation string
}

// Public returns the answer-free question, safe to send to the client.
func (c Checkpoint) Public() Question { return c.Question }

// Result is the instant pass/fail feedback shown after an answer.
type Result struct {
	Correct      bool   `json:"correct"`
	CorrectIndex int    `json:"correct_index"`
	Explanation  string `json:"explanation"`
}

// Check grades an answer index against the checkpoint.
func (c Checkpoint) Check(answer int) Result {
	return Result{
		Correct:      answer == c.Answer,
		CorrectIndex: c.Answer,
		Explanation:  c.Explanation,
	}
}

// Ref describes the skill under test plus useful graph context so generated
// questions can offer plausible alternatives.
type Ref struct {
	SkillID     int
	Name        string
	Parent      string   // direct prerequisite, "" when it is a root skill
	Children    []string // direct children, used when there is no parent
	Distractors []string // optional, more relevant wrong answers
}

// Generate returns a checkpoint for a skill, using a curated question when one
// exists and a graph-derived question otherwise.
func Generate(ref Ref) Checkpoint {
	name := strings.TrimSpace(ref.Name)
	if e, ok := bank[strings.ToLower(name)]; ok {
		return Checkpoint{
			Question: Question{
				SkillID:   ref.SkillID,
				SkillName: name,
				Prompt:    e.prompt,
				Options:   e.options,
			},
			Answer:      e.answer,
			Explanation: e.explanation,
		}
	}
	return generated(ref)
}

// generated builds a fallback question from the skill's place in the taxonomy.
func generated(ref Ref) Checkpoint {
	name := strings.TrimSpace(ref.Name)
	distractors := uniqueStrings(append(append([]string{}, ref.Distractors...), pool...))

	switch {
	case strings.TrimSpace(ref.Parent) != "":
		correct := ref.Parent
		opts, answer := arrange(correct, pickDistractors(distractors, correct, name, 3), ref.SkillID)
		return Checkpoint{
			Question: Question{
				SkillID:   ref.SkillID,
				SkillName: name,
				Prompt:    fmt.Sprintf("To learn %s well, which foundation should you already have?", name),
				Options:   opts,
			},
			Answer:      answer,
			Explanation: fmt.Sprintf("%s is a foundational skill that %s builds on in the skill graph.", correct, name),
		}

	case len(ref.Children) > 0:
		correct := ref.Children[0]
		opts, answer := arrange(correct, pickDistractors(distractors, correct, name, 3), ref.SkillID)
		return Checkpoint{
			Question: Question{
				SkillID:   ref.SkillID,
				SkillName: name,
				Prompt:    fmt.Sprintf("Which skill is a direct, more specialised step beyond %s?", name),
				Options:   opts,
			},
			Answer:      answer,
			Explanation: fmt.Sprintf("%s sits directly on top of %s in the skill graph.", correct, name),
		}

	default:
		opts, answer := arrange(
			"Understand its core concepts through a small, hands-on project",
			pickDistractors(distractors, "", name, 3), ref.SkillID,
		)
		return Checkpoint{
			Question: Question{
				SkillID:   ref.SkillID,
				SkillName: name,
				Prompt:    fmt.Sprintf("What is the most effective way to confirm you understand %s?", name),
				Options:   opts,
			},
			Answer:      answer,
			Explanation: "Building something small end to end is the most reliable way to prove real understanding.",
		}
	}
}

// arrange places the correct answer among the distractors at a position derived
// from the skill ID, so the answer is not always first.
func arrange(correct string, distractors []string, skillID int) ([]string, int) {
	opts := make([]string, 0, 1+len(distractors))
	opts = append(opts, correct)
	opts = append(opts, distractors...)

	shift := 0
	if len(opts) > 0 {
		shift = ((skillID % len(opts)) + len(opts)) % len(opts)
	}
	rotated := append(append([]string{}, opts[shift:]...), opts[:shift]...)
	answer := 0
	for i, o := range rotated {
		if o == correct {
			answer = i
			break
		}
	}
	return rotated, answer
}

// pickDistractors returns up to n wrong answers, preferring the supplied
// distractors and skipping the correct answer and the skill itself.
func pickDistractors(distractors []string, correct, skill string, n int) []string {
	out := make([]string, 0, n)
	seen := map[string]bool{strings.ToLower(correct): true, strings.ToLower(skill): true}
	for _, d := range distractors {
		d = strings.TrimSpace(d)
		key := strings.ToLower(d)
		if d == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, d)
		if len(out) == n {
			break
		}
	}
	return out
}

func uniqueStrings(xs []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		x = strings.TrimSpace(x)
		key := strings.ToLower(x)
		if x == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, x)
	}
	return out
}

// pool supplies plausible wrong answers for graph-derived questions.
var pool = []string{
	"Git", "Docker", "REST API", "SQL", "JavaScript", "TypeScript", "Python",
	"Linux", "Microservices", "JSON", "HTML", "CSS", "Redis", "AWS",
	"Kubernetes", "PostgreSQL", "Node.js", "PHP", "Java",
}

type entry struct {
	prompt      string
	options     []string
	answer      int
	explanation string
}

// bank holds curated questions, keyed by lowercase skill name.
var bank = map[string]entry{
	"golang": {
		prompt:      "In Go, how are errors conventionally handled?",
		options:     []string{"Returned as values and checked by the caller", "Caught with try/catch blocks", "Thrown and caught with defer", "Ignored unless logged"},
		answer:      0,
		explanation: "Go returns errors as ordinary values from functions; the caller checks and handles them explicitly.",
	},
	"docker": {
		prompt:      "What does a Dockerfile describe?",
		options:     []string{"A set of instructions to build a container image", "A running container instance", "A network policy between containers", "A registry of published images"},
		answer:      0,
		explanation: "A Dockerfile is the recipe used to build an image; containers are running instances of that image.",
	},
	"git": {
		prompt:      "What does 'git commit' do?",
		options:     []string{"Records the staged changes as a new snapshot", "Uploads changes to a remote", "Creates a new branch", "Merges two branches"},
		answer:      0,
		explanation: "A commit snapshots the currently staged changes; pushing uploads them and branching creates lines of work.",
	},
	"rest api": {
		prompt:      "Which HTTP method is idempotent and used to replace a resource?",
		options:     []string{"PUT", "POST", "PATCH", "CONNECT"},
		answer:      0,
		explanation: "PUT replaces a resource and is idempotent; POST usually creates a new resource and is not idempotent.",
	},
	"sql": {
		prompt:      "Which clause filters rows before grouping in SQL?",
		options:     []string{"WHERE", "HAVING", "ORDER BY", "LIMIT"},
		answer:      0,
		explanation: "WHERE filters individual rows before aggregation; HAVING filters after grouping.",
	},
	"postgresql": {
		prompt:      "Which data type in PostgreSQL stores JSON in a binary, indexable form?",
		options:     []string{"jsonb", "json", "text", "blob"},
		answer:      0,
		explanation: "jsonb stores JSON in a decomposed binary form that can be indexed and queried efficiently.",
	},
	"mysql": {
		prompt:      "Which storage engine is MySQL's default and supports transactions?",
		options:     []string{"InnoDB", "MyISAM", "MEMORY", "CSV"},
		answer:      0,
		explanation: "InnoDB is the default engine and supports transactions, row-level locking and foreign keys.",
	},
	"javascript": {
		prompt:      "What does the '===' operator check?",
		options:     []string{"Value and type equality", "Value equality with type coercion", "Reference equality only", "Object identity only"},
		answer:      0,
		explanation: "=== compares value and type without coercion; == performs type coercion and is the looser check.",
	},
	"typescript": {
		prompt:      "What is TypeScript's relationship to JavaScript?",
		options:     []string{"A typed superset that compiles to JavaScript", "A separate runtime that replaces JavaScript", "A JavaScript framework", "A package manager"},
		answer:      0,
		explanation: "TypeScript adds static types on top of JavaScript and compiles down to plain JavaScript.",
	},
	"react.js": {
		prompt:      "In React, what triggers a component to re-render?",
		options:     []string{"A change to its state or props", "Any DOM mutation", "A page reload", "A new HTTP request"},
		answer:      0,
		explanation: "React re-renders when a component's state or props change, then reconciles the DOM.",
	},
	"node.js": {
		prompt:      "Node.js is best described as what?",
		options:     []string{"A JavaScript runtime built on an event loop", "A browser DOM implementation", "A relational database", "A CSS preprocessor"},
		answer:      0,
		explanation: "Node.js runs JavaScript outside the browser using an event-driven, non-blocking event loop.",
	},
	"php": {
		prompt:      "How does PHP typically run a web request?",
		options:     []string{"The server executes a script per request", "A long-running daemon holds all state", "It compiles to native machine code", "It runs inside the browser"},
		answer:      0,
		explanation: "In the classic model, PHP scripts execute per request and do not share memory between requests.",
	},
	"laravel": {
		prompt:      "In Laravel, what is Eloquent?",
		options:     []string{"An ORM mapping database rows to model classes", "A templating engine", "A queue driver", "A routing package"},
		answer:      0,
		explanation: "Eloquent is Laravel's Active Record ORM; Blade handles templating and the router maps URLs to controllers.",
	},
	"python": {
		prompt:      "Which statement about Python and concurrency is accurate?",
		options:     []string{"The GIL limits CPU-bound threads, so multiprocessing or async is often used", "Threads always give true CPU parallelism", "Async cannot be used for I/O", "Python has no concurrency support"},
		answer:      0,
		explanation: "The GIL serialises CPU-bound threads; multiprocessing or asyncio is used for real parallelism or I/O.",
	},
	"kubernetes": {
		prompt:      "What is a Kubernetes Pod?",
		options:     []string{"The smallest deployable unit holding one or more containers", "A physical server", "A namespace", "A persistent volume"},
		answer:      0,
		explanation: "A Pod is the smallest deployable unit and can hold one or more tightly coupled containers.",
	},
	"aws": {
		prompt:      "Which AWS service provides object storage?",
		options:     []string{"S3", "EC2", "RDS", "SQS"},
		answer:      0,
		explanation: "S3 is object storage; EC2 is compute, RDS is managed databases and SQS is a message queue.",
	},
	"microservices": {
		prompt:      "What is a key trade-off of microservices?",
		options:     []string{"Independent scaling and deployment at the cost of operational complexity", "Simpler operations with no distributed coordination", "Guaranteed strong consistency by default", "No need for monitoring"},
		answer:      0,
		explanation: "Microservices buy independent scaling and deployment but add network, deployment and observability complexity.",
	},
	"linux": {
		prompt:      "Which command shows the running processes in a Linux shell?",
		options:     []string{"ps", "ls", "cd", "mount"},
		answer:      0,
		explanation: "ps lists running processes; ls lists files, cd changes directory and mount attaches filesystems.",
	},
	"html": {
		prompt:      "What is the role of HTML in a web page?",
		options:     []string{"It defines the document structure and meaning", "It styles the appearance", "It adds interactivity", "It stores data on the server"},
		answer:      0,
		explanation: "HTML provides structure and semantics; CSS styles it and JavaScript adds behaviour.",
	},
	"css": {
		prompt:      "Which CSS box-sizing value includes padding and border in an element's width?",
		options:     []string{"border-box", "content-box", "padding-box", "margin-box"},
		answer:      0,
		explanation: "border-box includes padding and border in the declared width, which makes layout math predictable.",
	},
	"json": {
		prompt:      "Which value is valid JSON?",
		options:     []string{"{\"name\": \"Ada\", \"age\": 36}", "{name: 'Ada'}", "{\"name\": \"Ada\",}", "[1, 2, 3,]"},
		answer:      0,
		explanation: "JSON requires double-quoted keys and strings and forbids trailing commas.",
	},
	"jwt": {
		prompt:      "What are the three parts of a JSON Web Token?",
		options:     []string{"Header, payload and signature", "Key, value and hash", "Issuer, audience and subject", "User, role and expiry"},
		answer:      0,
		explanation: "A JWT is header.payload.signature, each base64url-encoded and separated by dots.",
	},
	"graphql": {
		prompt:      "What is a core advantage of GraphQL over classic REST?",
		options:     []string{"Clients request exactly the fields they need in one query", "It removes the need for a schema", "It always uses HTTP GET", "It requires no server"},
		answer:      0,
		explanation: "GraphQL lets clients specify the exact fields they need, avoiding over- and under-fetching.",
	},
	"redis": {
		prompt:      "Where does Redis keep its data?",
		options:     []string{"Primarily in memory, with optional persistence", "Only on disk", "In the browser", "In a relational table"},
		answer:      0,
		explanation: "Redis is an in-memory data store with optional persistence, which is why it is fast for caching.",
	},
	"terraform": {
		prompt:      "What does Terraform manage?",
		options:     []string{"Infrastructure as declarative code", "Application business logic", "CSS styling", "Database migrations only"},
		answer:      0,
		explanation: "Terraform provisions and manages infrastructure from declarative configuration files.",
	},
	"github actions": {
		prompt:      "What is a GitHub Actions workflow?",
		options:     []string{"A YAML-defined automation triggered by repository events", "A shell script run locally", "A container registry", "A branch protection rule"},
		answer:      0,
		explanation: "Workflows are YAML files that run jobs in response to events such as push or pull request.",
	},
	"java": {
		prompt:      "Which statement about Java is correct?",
		options:     []string{"It compiles to bytecode executed by the JVM", "It is interpreted line by line with no compilation", "It runs only in the browser", "It has no garbage collection"},
		answer:      0,
		explanation: "Java compiles to bytecode that runs on the JVM, which also manages memory via garbage collection.",
	},
	"spring boot": {
		prompt:      "What does Spring Boot primarily simplify?",
		options:     []string{"Bootstrapping and configuring Spring applications", "Writing SQL queries", "Styling web pages", "Compiling Java to native code"},
		answer:      0,
		explanation: "Spring Boot provides sensible defaults and auto-configuration to get a Spring app running quickly.",
	},
	"bash": {
		prompt:      "What is a Bash script?",
		options:     []string{"A text file of shell commands executed in sequence", "A compiled binary", "A database query language", "A markup language"},
		answer:      0,
		explanation: "A Bash script is an interpreted sequence of shell commands, often used for automation.",
	},
	"mongodb": {
		prompt:      "How does MongoDB store records?",
		options:     []string{"As flexible BSON documents in collections", "As fixed rows in tables", "As key-value pairs only", "As flat CSV files"},
		answer:      0,
		explanation: "MongoDB is a document database: records are BSON documents grouped into collections.",
	},
	"vite": {
		prompt:      "What is Vite best known for?",
		options:     []string{"Fast dev server and build tooling for frontend projects", "A database engine", "A CSS framework", "A backend runtime"},
		answer:      0,
		explanation: "Vite serves modules over native ESM for near-instant dev startup and produces optimised production builds.",
	},
	"jest": {
		prompt:      "What is Jest?",
		options:     []string{"A JavaScript testing framework", "A package manager", "A CSS preprocessor", "A database"},
		answer:      0,
		explanation: "Jest is a JavaScript test runner with built-in assertions, mocking and snapshots.",
	},
	"tailwind": {
		prompt:      "How does Tailwind CSS work?",
		options:     []string{"It provides utility classes you compose directly in markup", "It injects inline styles at runtime", "It is a JavaScript framework", "It replaces HTML"},
		answer:      0,
		explanation: "Tailwind is a utility-first CSS framework: you style by composing small classes in your markup.",
	},
	"angular": {
		prompt:      "Angular is best described as what?",
		options:     []string{"A full framework with dependency injection and TypeScript by default", "A lightweight view library only", "A CSS framework", "A backend runtime"},
		answer:      0,
		explanation: "Angular is an opinionated full framework including DI, routing and forms, written in TypeScript.",
	},
	"vue.js": {
		prompt:      "Which file extension does a Vue single-file component use?",
		options:     []string{".vue", ".vjs", ".vuex", ".jsx"},
		answer:      0,
		explanation: "Single-file components use the .vue extension and bundle template, script and style blocks.",
	},
	"express.js": {
		prompt:      "In Express, what does a route handler receive?",
		options:     []string{"The request and response objects", "Only the request body", "A database connection only", "Nothing"},
		answer:      0,
		explanation: "Express passes (req, res) to route handlers, plus next for delegation to further middleware.",
	},
	"fastapi": {
		prompt:      "What is FastAPI known for?",
		options:     []string{"Async Python APIs with automatic validation and docs", "A synchronous-only ORM", "A JavaScript framework", "A database engine"},
		answer:      0,
		explanation: "FastAPI builds async Python APIs with Pydantic validation and auto-generated OpenAPI docs.",
	},
	"pandas": {
		prompt:      "What is the core data structure of pandas?",
		options:     []string{"The DataFrame", "The dictionary", "The tuple", "The pointer"},
		answer:      0,
		explanation: "pandas centres on the DataFrame, a labelled, tabular structure for data analysis.",
	},
	"numpy": {
		prompt:      "What is NumPy's central object?",
		options:     []string{"The n-dimensional array", "The linked list", "The hash table", "The JSON document"},
		answer:      0,
		explanation: "NumPy provides the ndarray, a fast, fixed-type multidimensional array for numerical work.",
	},
	"flutter": {
		prompt:      "What language is Flutter built around?",
		options:     []string{"Dart", "Python", "Kotlin", "Swift"},
		answer:      0,
		explanation: "Flutter apps are written in Dart and compile to native code for multiple platforms.",
	},
	"laravel framework": {
		prompt:      "Which Laravel feature maps URLs to controller actions?",
		options:     []string{"The router", "The queue", "The container", "The cache"},
		answer:      0,
		explanation: "Laravel's router maps incoming URLs to controller actions; the container resolves dependencies.",
	},
	"wordpress": {
		prompt:      "What is WordPress primarily?",
		options:     []string{"A PHP-based content management system", "A JavaScript framework", "A database engine", "A CSS framework"},
		answer:      0,
		explanation: "WordPress is a PHP content management system built around themes and plugins.",
	},
	"devops": {
		prompt:      "What is the central goal of DevOps?",
		options:     []string{"Shortening the feedback loop between development and operations", "Writing more manual runbooks", "Removing all automation", "Avoiding version control"},
		answer:      0,
		explanation: "DevOps culture and automation shorten the loop between building and running software.",
	},
	"svelte": {
		prompt:      "How does Svelte differ from many frameworks?",
		options:     []string{"It compiles components into efficient plain JavaScript at build time", "It interprets components in the browser at runtime", "It is a backend framework", "It only works with TypeScript"},
		answer:      0,
		explanation: "Svelte shifts work to the compiler, producing minimal runtime JavaScript instead of a virtual DOM.",
	},
}
