package agent

import "strings"

// TranslateInput is everything the mental-model translator needs. The home
// stack is inferred from the skills the developer already knows and the target
// stack from the skills they still need (falling back to the goal title).
type TranslateInput struct {
	GoalTitle string     `json:"goal_title"`
	Known     []SkillRef `json:"known"`
	Missing   []SkillRef `json:"missing"`
}

// Concept is one mapping from a familiar home-stack idea to its analogue in the
// target stack, with a short explanation of what actually changes.
type Concept struct {
	Home        string `json:"home"`
	Target      string `json:"target"`
	Explanation string `json:"explanation"`
}

// TranslateResult is the mental-model translation plus how it was produced.
type TranslateResult struct {
	Mode        string    `json:"mode"`
	Model       string    `json:"model,omitempty"`
	HomeStack   string    `json:"home_stack"`
	TargetStack string    `json:"target_stack"`
	Summary     string    `json:"summary"`
	Concepts    []Concept `json:"concepts"`
	Reason      string    `json:"reason,omitempty"`
}

// stack describes a technology family we can recognise from skill names.
type stack struct {
	key    string
	label  string
	signal []string // lowercase skill names that point at this stack
}

// stackOrder fixes the detection priority so results are deterministic.
var stackOrder = []stack{
	{key: "php", label: "PHP / Laravel", signal: []string{"php", "laravel", "wordpress"}},
	{key: "dotnet", label: ".NET / C#", signal: []string{".net", ".net core", "c#"}},
	{key: "java", label: "Java / JVM", signal: []string{"java", "spring boot", "kotlin"}},
	{key: "ruby", label: "Ruby / Rails", signal: []string{"ruby", "ruby on rails"}},
	{key: "python", label: "Python", signal: []string{"python", "django", "flask", "fastapi", "pandas", "numpy"}},
	{key: "javascript", label: "JavaScript / Node.js", signal: []string{"javascript", "typescript", "node.js", "react.js", "vue.js", "angular", "next.js", "express.js", "jquery"}},
	{key: "dart", label: "Dart / Flutter", signal: []string{"dart", "flutter"}},
	{key: "go", label: "Go", signal: []string{"golang", "go"}},
}

// detectStack returns the first stack family signalled by the given skill
// names, or "" when nothing matches.
func detectStack(refs []SkillRef) string {
	for _, st := range stackOrder {
		for _, sig := range st.signal {
			for _, r := range refs {
				if strings.EqualFold(strings.TrimSpace(r.Name), sig) {
					return st.key
				}
			}
		}
	}
	return ""
}

func stackLabel(key string) string {
	for _, st := range stackOrder {
		if st.key == key {
			return st.label
		}
	}
	return "your current stack"
}

// goFromStack maps a familiar home stack onto Go, focused on the mental-model
// shifts a developer actually has to make.
var goFromStack = map[string][]Concept{
	"php": {
		{Home: "Eloquent ORM (models)", Target: "Structs + database/sql or sqlc", Explanation: "Go has no ActiveRecord. You define plain structs and pass them to explicit queries; scanning rows into structs replaces magic model objects."},
		{Home: "Controllers", Target: "net/http handlers (http.HandlerFunc)", Explanation: "A controller method becomes a handler func that takes *http.Request and *http.ResponseWriter. There is no framework dispatching by convention."},
		{Home: "Service classes", Target: "Plain Go packages and functions", Explanation: "Services become packages of free functions or small structs with methods; behaviour is composed by passing dependencies in, not by facades or the container."},
		{Home: "Middleware", Target: "Handler decorators", Explanation: "Middleware is just a func(http.Handler) http.Handler that wraps the next handler - the same chain idea, expressed as plain values."},
		{Home: "Facades / global helpers", Target: "Explicit dependency injection", Explanation: "No global facades. You build a struct that holds its dependencies (db, logger, config) and pass it to handlers."},
		{Home: "Artisan commands", Target: "Small main packages / flag parsing", Explanation: "CLI entry points become separate main packages or subcommands using the standard flag package."},
		{Home: "Blade templates", Target: "html/template", Explanation: "Server-side rendering moves to html/template, which escapes output automatically and composes layouts with template definitions."},
		{Home: "Composer", Target: "Go modules (go.mod)", Explanation: "Dependencies are recorded in go.mod and resolved from the module cache; there is no vendor autoloader at runtime."},
		{Home: "PHPUnit", Target: "testing package + go test", Explanation: "Table-driven tests in *_test.go files replace PHPUnit classes; assertions are ordinary if statements."},
		{Home: "Exceptions (try/catch)", Target: "Explicit error return values", Explanation: "Functions return (result, error) and you handle errors where they happen instead of catching them higher up."},
	},
	"javascript": {
		{Home: "npm packages", Target: "Go modules (go.mod)", Explanation: "Imports are resolved from module paths recorded in go.mod; there is no node_modules and no runtime require."},
		{Home: "Promises / async-await", Target: "Goroutines + channels + context", Explanation: "Concurrency is built in. You launch goroutines and coordinate with channels or sync primitives, and pass context.Context for cancellation."},
		{Home: "Classes & inheritance", Target: "Structs + interfaces (composition)", Explanation: "Go favours small interfaces and composition over class hierarchies; a type satisfies an interface implicitly by having the methods."},
		{Home: "Express routes", Target: "net/http ServeMux patterns", Explanation: "Routes become mux.HandleFunc(\"GET /path\", handler) with typed method patterns instead of app.get/.post callbacks."},
		{Home: "Callbacks & events", Target: "Channels and select", Explanation: "Event flow becomes explicit channel sends and select statements rather than the event-loop callback style."},
		{Home: "TypeScript interfaces", Target: "Go interface types", Explanation: "Structural typing is similar, but Go interfaces are satisfied implicitly and carry no types at runtime."},
		{Home: "Jest / Mocha", Target: "testing package + go test", Explanation: "Table-driven tests in *_test.go files and 'go test' replace the JS test runner and assertion libraries."},
		{Home: "try/catch", Target: "Explicit error values", Explanation: "Errors are returned as values and checked immediately; panics are reserved for truly exceptional bugs."},
	},
	"python": {
		{Home: "pip / requirements.txt", Target: "Go modules (go.mod)", Explanation: "go.mod records module paths and versions; dependencies are compiled in, not installed into an environment at runtime."},
		{Home: "Django / Flask views", Target: "net/http handlers", Explanation: "A view becomes a func(w http.ResponseWriter, r *http.Request); routing is explicit through the ServeMux."},
		{Home: "Classes & duck typing", Target: "Structs + interfaces", Explanation: "Interfaces are satisfied implicitly, but the compiler checks them statically - you keep duck typing with earlier feedback."},
		{Home: "Decorators", Target: "Higher-order functions / middleware", Explanation: "Wrapper functions that take and return handlers or functions play the role decorators do in Python."},
		{Home: "asyncio", Target: "Goroutines + channels", Explanation: "Concurrency uses goroutines and channels with sync primitives; context.Context handles cancellation and timeouts."},
		{Home: "pytest", Target: "testing package + go test", Explanation: "Table-driven tests in *_test.go files replace pytest; fixtures become plain helper functions."},
		{Home: "Exceptions", Target: "Explicit error returns", Explanation: "Functions return (value, error) and callers handle errors explicitly rather than raising and catching."},
	},
	"java": {
		{Home: "Maven / Gradle", Target: "Go modules (go.mod)", Explanation: "go.mod and the module cache replace the JVM build tool for dependency resolution and version pinning."},
		{Home: "Spring controllers", Target: "net/http handlers", Explanation: "Annotated controllers become plain handler funcs wired into the ServeMux; injection is manual via struct fields."},
		{Home: "Dependency injection", Target: "Constructor-style wiring", Explanation: "There is no DI container by default: you build structs with their dependencies as fields and pass them around."},
		{Home: "Interfaces & generics", Target: "Implicit interfaces", Explanation: "A type satisfies an interface by implementing its methods - no 'implements' keyword - keeping decoupling cheap."},
		{Home: "Threads / ExecutorService", Target: "Goroutines + channels", Explanation: "Goroutines are lightweight and scheduled by the runtime; channels and sync types coordinate them safely."},
		{Home: "JUnit", Target: "testing package + go test", Explanation: "Table-driven tests and 'go test' replace JUnit; there is no annotation-driven runner."},
		{Home: "Checked exceptions", Target: "Explicit error values", Explanation: "Errors are ordinary return values, so the compiler does not force you to declare them - discipline and linters do."},
	},
	"dotnet": {
		{Home: "NuGet", Target: "Go modules (go.mod)", Explanation: "go.mod replaces NuGet for dependency management, with module paths instead of package identifiers."},
		{Home: "ASP.NET controllers", Target: "net/http handlers", Explanation: "Controller actions become handler funcs; routing is explicit ServeMux patterns rather than attribute routing."},
		{Home: "DI container (built-in)", Target: "Manual struct wiring", Explanation: "Go passes dependencies in as struct fields and function arguments instead of resolving them from a container."},
		{Home: "async/await", Target: "Goroutines + channels", Explanation: "Asynchrony is expressed with goroutines, channels and context rather than async methods returning Task."},
		{Home: "LINQ", Target: "Explicit loops + sort/slices helpers", Explanation: "Collection pipelines become straightforward loops and the slices/sort standard packages."},
		{Home: "xUnit / NUnit", Target: "testing package + go test", Explanation: "Table-driven tests in *_test.go files replace the .NET test frameworks."},
	},
	"ruby": {
		{Home: "Bundler / Gemfile", Target: "Go modules (go.mod)", Explanation: "go.mod records dependencies and versions, replacing the Gemfile and bundler resolution."},
		{Home: "Rails controllers", Target: "net/http handlers", Explanation: "Actions become handler funcs wired to the ServeMux; conventions are replaced by explicit routing."},
		{Home: "ActiveRecord", Target: "Structs + database/sql", Explanation: "Models become structs and explicit queries; there are no callbacks or migrations magic in the standard library."},
		{Home: "Blocks / mixins", Target: "Functions, interfaces, embedding", Explanation: "Code reuse moves to first-class functions, interfaces and struct embedding instead of mixin modules."},
		{Home: "RSpec", Target: "testing package + go test", Explanation: "Table-driven tests replace RSpec example groups; there is no DSL."},
	},
	"dart": {
		{Home: "pub / pubspec.yaml", Target: "Go modules (go.mod)", Explanation: "go.mod records module paths and versions, replacing pubspec and the pub tool."},
		{Home: "Widgets & build methods", Target: "HTTP handlers + templates", Explanation: "On the server side, UI composition becomes handler responses and html/template rendering."},
		{Home: "async/await / Futures", Target: "Goroutines + channels", Explanation: "Async work is expressed with goroutines, channels and context instead of Futures and Streams."},
		{Home: "mixins & extends", Target: "Interfaces + struct embedding", Explanation: "Reuse leans on implicit interfaces and embedding rather than mixin inheritance."},
		{Home: "package:test", Target: "testing package + go test", Explanation: "Table-driven tests in *_test.go files replace the Dart test package."},
	},
}

// goUniversal is used when the home stack cannot be identified but the target
// is Go. It captures the shifts almost every newcomer faces.
var goUniversal = []Concept{
	{Home: "Package manager", Target: "Go modules (go.mod)", Explanation: "Dependencies live in go.mod and are resolved from the module cache; there is no separate runtime registry."},
	{Home: "Classes & inheritance", Target: "Structs + interfaces", Explanation: "Go composes with small interfaces and embedding; types satisfy interfaces implicitly."},
	{Home: "Exceptions / try-catch", Target: "Explicit error returns", Explanation: "Functions return (value, error) and callers handle errors at the call site."},
	{Home: "Async callbacks / futures", Target: "Goroutines + channels", Explanation: "Concurrency is built in: goroutines run concurrently and channels coordinate them."},
	{Home: "Test framework", Target: "testing package + go test", Explanation: "Table-driven tests in *_test.go files run with the built-in 'go test' command."},
}

// genericConcepts is used when the target is not Go: it maps universal
// cross-stack ideas onto the target stack label.
func genericConcepts(targetLabel string) []Concept {
	return []Concept{
		{Home: "Your package manager", Target: targetLabel + " package manager", Explanation: "Dependency resolution and version pinning move to the target ecosystem's tool."},
		{Home: "Your abstraction units (classes/modules)", Target: targetLabel + " idiomatic units", Explanation: "Reuse and composition follow the target language's conventions rather than the ones you are used to."},
		{Home: "Your error handling", Target: targetLabel + " error handling", Explanation: "Errors, exceptions and result types differ - adopt the target's idiom instead of translating literally."},
		{Home: "Your concurrency model", Target: targetLabel + " concurrency model", Explanation: "Threads, coroutines and event loops differ; learn how the target schedules concurrent work."},
		{Home: "Your test runner", Target: targetLabel + " test runner", Explanation: "Testing libraries and runners differ; the key ideas (arrange/act/assert) transfer."},
	}
}

// conceptMap returns the concepts, the home-stack label and the target-stack
// label that best describe this translation.
func conceptMap(homeKey, targetKey string) ([]Concept, string, string) {
	homeLabel := stackLabel(homeKey)
	targetLabel := stackLabel(targetKey)

	var concepts []Concept
	if targetKey == "go" {
		if cs, ok := goFromStack[homeKey]; ok {
			concepts = cs
		} else {
			concepts = goUniversal
		}
	} else {
		concepts = genericConcepts(targetLabel)
	}
	return concepts, homeLabel, targetLabel
}
