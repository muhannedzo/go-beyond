package api

// GoalTemplate is a ready-made goal the user can pick instead of building one
// by hand. Skill IDs refer to nodes in skills.json.
type GoalTemplate struct {
	Title       string `json:"title"`
	Type        string `json:"type"`
	Description string `json:"description"`
	TargetSkills []int `json:"target_skills"`
}

// goalTemplates seeds the UI with common roles, projects and "new stack" goals.
func goalTemplates() []GoalTemplate {
	return []GoalTemplate{
		{
			Title:        "Backend Developer (Go)",
			Type:         "role",
			Description:  "Ship production HTTP services in Go, backed by PostgreSQL and containers.",
			TargetSkills: []int{52, 233, 204, 13, 14, 377, 71},
		},
		{
			Title:        "Frontend Developer (React)",
			Type:         "role",
			Description:  "Build modern, typed web apps with React on top of the JavaScript platform.",
			TargetSkills: []int{7, 26, 9, 21, 22, 377},
		},
		{
			Title:        "Full-Stack Engineer (Node.js)",
			Type:         "role",
			Description:  "Own features end to end with Node.js on the server and React in the browser.",
			TargetSkills: []int{7, 26, 33, 49, 9, 14, 13},
		},
		{
			Title:        "DevOps Engineer",
			Type:         "role",
			Description:  "Automate build, release and operations across cloud infrastructure.",
			TargetSkills: []int{177, 97, 13, 88, 152, 17, 1183},
		},
		{
			Title:        "Data Engineer",
			Type:         "role",
			Description:  "Move and transform data reliably with Python and SQL.",
			TargetSkills: []int{75, 92, 179, 14, 173, 13},
		},
		{
			Title:        "AI Engineer",
			Type:         "role",
			Description:  "Build LLM-powered products, from prompting to retrieval-augmented apps.",
			TargetSkills: []int{75, 1336, 1574, 558, 559, 612, 1319},
		},
		{
			Title:        "Mobile Developer (Flutter)",
			Type:         "role",
			Description:  "Deliver cross-platform mobile apps with Dart and Flutter.",
			TargetSkills: []int{186, 42, 388, 139, 377, 233},
		},
		{
			Title:        "Java Backend Developer",
			Type:         "role",
			Description:  "Build service-oriented backends on the JVM with Spring Boot.",
			TargetSkills: []int{56, 80, 14, 377, 13, 177},
		},
		{
			Title:        "Adopt Go (new stack)",
			Type:         "stack",
			Description:  "Move from your current language into idiomatic Go, tooling included.",
			TargetSkills: []int{52, 233, 377, 13, 204},
		},
		{
			Title:        "Adopt TypeScript (new stack)",
			Type:         "stack",
			Description:  "Add a type system and modern tooling to your JavaScript workflow.",
			TargetSkills: []int{7, 26, 1159, 233},
		},
		{
			Title:        "Add a REST API to my app",
			Type:         "project",
			Description:  "Design and expose a well-behaved REST API, then test it.",
			TargetSkills: []int{221, 377, 256, 1203, 74},
		},
	}
}
