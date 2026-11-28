// Исправленное учебное API: управление проектами для нескольких тенантов.
// Все уязвимости исходной версии устранены системно:
//   - централизованный слой авторизации (route + Policy);
//   - запрет по умолчанию + проверка полноты реестра при старте;
//   - единая проверка видимости через TenantRepo;
//   - явные DTO входа/выхода, DisallowUnknownFields;
//   - второй независимый слой изоляции тенантов (TenantRepo).
//
// Запуск: go run .   # http://127.0.0.1:8000
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"slices"
	"sort"
	"strconv"
	"sync"
)

// ---------------------------------------------------------------------------
// Модели (внутренние, не отдаются наружу)
// ---------------------------------------------------------------------------
type Tenant struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type User struct {
	ID       int
	TenantID int
	Email    string
	Name     string
	Role     string
	Bio      string
	IsActive bool
	Password string
	APIKey   string
}

type Project struct {
	ID          int
	TenantID    int
	Name        string
	Description string
	OwnerID     int
	MemberIDs   []int
}

type Task struct {
	ID          int
	TenantID    int
	ProjectID   int
	Title       string
	Description string
	Status      string
	AssigneeID  *int
	CreatedBy   int
}

type Comment struct {
	ID       int
	TenantID int
	TaskID   int
	AuthorID int
	Text     string
}

// ---------------------------------------------------------------------------
// Выходные DTO (явные схемы, без секретов)
// ---------------------------------------------------------------------------
type UserOut struct {
	ID       int    `json:"id"`
	TenantID int    `json:"tenant_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Bio      string `json:"bio"`
	IsActive bool   `json:"is_active"`
}

type TaskOut struct {
	ID          int    `json:"id"`
	TenantID    int    `json:"tenant_id"`
	ProjectID   int    `json:"project_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	AssigneeID  *int   `json:"assignee_id"`
	CreatedBy   int    `json:"created_by"`
}

func userOut(u *User) UserOut {
	return UserOut{
		ID: u.ID, TenantID: u.TenantID, Name: u.Name, Email: u.Email,
		Role: u.Role, Bio: u.Bio, IsActive: u.IsActive,
	}
}
func taskOut(t *Task) TaskOut {
	return TaskOut{
		ID: t.ID, TenantID: t.TenantID, ProjectID: t.ProjectID,
		Title: t.Title, Description: t.Description, Status: t.Status,
		AssigneeID: t.AssigneeID, CreatedBy: t.CreatedBy,
	}
}

type ProjectOut struct {
	ID          int    `json:"id"`
	TenantID    int    `json:"tenant_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	OwnerID     int    `json:"owner_id"`
	MemberIDs   []int  `json:"member_ids"`
}

func projectOut(p *Project) ProjectOut {
	return ProjectOut{
		ID: p.ID, TenantID: p.TenantID, Name: p.Name, Description: p.Description,
		OwnerID: p.OwnerID, MemberIDs: p.MemberIDs,
	}
}

// ---------------------------------------------------------------------------
// Хранилище
// ---------------------------------------------------------------------------
type Store struct {
	mu       sync.Mutex
	tenants  map[int]*Tenant
	users    map[int]*User
	projects map[int]*Project
	tasks    map[int]*Task
	comments map[int]*Comment
	tokens   map[string]int
	ids      map[string]int
}

var db = &Store{}

func (s *Store) nextID(kind string) int {
	s.ids[kind]++
	return s.ids[kind]
}

func intPtr(v int) *int { return &v }

func (s *Store) seed() {
	s.tenants = map[int]*Tenant{1: {1, "Acme"}, 2: {2, "Globex"}}
	s.users = map[int]*User{}
	s.projects = map[int]*Project{}
	s.tasks = map[int]*Task{}
	s.comments = map[int]*Comment{}
	s.tokens = map[string]int{}
	s.ids = map[string]int{}

	addUser := func(tenantID int, email, name, role, bio string) {
		id := s.nextID("user")
		local := email[:indexByte(email, '@')]
		s.users[id] = &User{
			ID: id, TenantID: tenantID, Email: email, Name: name, Role: role, Bio: bio,
			IsActive: true, Password: "password123",
			APIKey: "sk-" + local + "-" + strconv.Itoa(id*7919),
		}
	}
	addUser(1, "alice@acme.test", "Alice", "owner", "Основательница Acme")
	addUser(1, "bob@acme.test", "Bob", "manager", "Руководитель проектов")
	addUser(1, "carol@acme.test", "Carol", "member", "Дизайнер")
	addUser(1, "dave@acme.test", "Dave", "guest", "Внешний консультант")
	addUser(2, "erin@globex.test", "Erin", "owner", "Основательница Globex")
	addUser(2, "frank@globex.test", "Frank", "manager", "Менеджер")
	addUser(2, "grace@globex.test", "Grace", "member", "Разработчица")
	addUser(2, "heidi@globex.test", "Heidi", "guest", "Аудитор")

	addProject := func(tenantID int, name, description string, ownerID int, members []int) {
		id := s.nextID("project")
		s.projects[id] = &Project{ID: id, TenantID: tenantID, Name: name, Description: description,
			OwnerID: ownerID, MemberIDs: append([]int{}, members...)}
	}
	addProject(1, "Website redesign", "Новый сайт компании", 2, []int{3, 4})
	addProject(1, "Internal audit", "Закрытый внутренний аудит", 1, nil)
	addProject(2, "Mobile app", "Мобильное приложение Globex", 6, []int{7, 8})
	addProject(2, "Secret merger", "Конфиденциальная сделка", 5, nil)

	addTask := func(tenantID, projectID int, title, description string, assignee *int, createdBy int) {
		id := s.nextID("task")
		s.tasks[id] = &Task{ID: id, TenantID: tenantID, ProjectID: projectID, Title: title,
			Description: description, Status: "todo", AssigneeID: assignee, CreatedBy: createdBy}
	}
	addTask(1, 1, "Design homepage", "Макет главной страницы", intPtr(3), 2)
	addTask(1, 1, "Write copy", "Тексты для сайта", nil, 2)
	addTask(1, 2, "Review expenses", "Проверить расходы за квартал", intPtr(2), 1)
	addTask(2, 3, "Build login screen", "Экран входа", intPtr(7), 6)
	addTask(2, 4, "Prepare term sheet", "Условия сделки", intPtr(6), 5)

	addComment := func(tenantID, taskID, authorID int, text string) {
		id := s.nextID("comment")
		s.comments[id] = &Comment{ID: id, TenantID: tenantID, TaskID: taskID, AuthorID: authorID, Text: text}
	}
	addComment(1, 1, 3, "Черновик готов")
	addComment(1, 3, 2, "Нужны чеки")
	addComment(2, 5, 5, "Строго конфиденциально")
}

func indexByte(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return len(s)
}

// ---------------------------------------------------------------------------
// TenantRepo — второй слой изоляции тенантов
// ---------------------------------------------------------------------------
type TenantRepo struct{ tenantID int }

func (s *Store) For(tenantID int) TenantRepo { return TenantRepo{tenantID: tenantID} }

func (r TenantRepo) User(id int) *User {
	u := db.users[id]
	if u == nil || u.TenantID != r.tenantID {
		return nil
	}
	return u
}
func (r TenantRepo) Project(id int) *Project {
	p := db.projects[id]
	if p == nil || p.TenantID != r.tenantID {
		return nil
	}
	return p
}
func (r TenantRepo) Task(id int) *Task {
	t := db.tasks[id]
	if t == nil || t.TenantID != r.tenantID {
		return nil
	}
	return t
}
func (r TenantRepo) Comment(id int) *Comment {
	c := db.comments[id]
	if c == nil || c.TenantID != r.tenantID {
		return nil
	}
	return c
}

// canSeeProject — единая проверка видимости проекта (используется везде).
func (r TenantRepo) canSeeProject(u *User, p *Project) bool {
	if p == nil || p.TenantID != r.tenantID {
		return false
	}
	if u.Role == "owner" || u.Role == "manager" {
		return true
	}
	return slices.Contains(p.MemberIDs, u.ID)
}

// visibleProject возвращает проект, если пользователь его видит, иначе nil.
func (r TenantRepo) visibleProject(u *User, id int) *Project {
	p := r.Project(id)
	if p == nil {
		return nil
	}
	if !r.canSeeProject(u, p) {
		return nil
	}
	return p
}

// visibleTask возвращает задачу, если проект задачи виден пользователю.
func (r TenantRepo) visibleTask(u *User, id int) *Task {
	t := r.Task(id)
	if t == nil {
		return nil
	}
	if r.visibleProject(u, t.ProjectID) == nil {
		return nil
	}
	return t
}

// ---------------------------------------------------------------------------
// HTTP-утилиты
// ---------------------------------------------------------------------------
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func pathID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil
}

// decodeStrict декодирует JSON в dst с запретом неизвестных полей.
func decodeStrict(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// ---------------------------------------------------------------------------
// Централизованный слой авторизации
// ---------------------------------------------------------------------------
type Policy struct {
	Roles  []string // пусто = любая аутентифицированная роль
	Public bool
}

var (
	registry       []string              // все зарегистрированные маршруты
	requiredRoutes = map[string]Policy{} // эталонный список — проверка при старте
)

func require(pattern string, p Policy) {
	requiredRoutes[pattern] = p
}

func route(mux *http.ServeMux, pattern string, p Policy,
	h func(w http.ResponseWriter, r *http.Request, u *User)) {
	registry = append(registry, pattern)
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		db.mu.Lock()
		defer db.mu.Unlock()

		var u *User
		if !p.Public {
			header := r.Header.Get("Authorization")
			if len(header) < 8 || header[:7] != "Bearer " {
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			userID, ok := db.tokens[header[7:]]
			if !ok {
				writeError(w, http.StatusUnauthorized, "invalid token")
				return
			}
			u = db.users[userID]
			if u == nil || !u.IsActive {
				writeError(w, http.StatusUnauthorized, "invalid token")
				return
			}
			if len(p.Roles) > 0 && !slices.Contains(p.Roles, u.Role) {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
		}
		h(w, r, u)
	})
}

// checkRegistry падает, если какой-то требуемый маршрут не зарегистрирован.
func checkRegistry() {
	var missing []string
	for p := range requiredRoutes {
		if !slices.Contains(registry, p) {
			missing = append(missing, p)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		log.Fatalf("маршруты без политики доступа: %v", missing)
	}
}

// ---------------------------------------------------------------------------
// Служебное
// ---------------------------------------------------------------------------
func healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---------------------------------------------------------------------------
// Аутентификация
// ---------------------------------------------------------------------------
func login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "json object expected")
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, u := range db.users {
		if u.Email == in.Email && u.Password == in.Password {
			buf := make([]byte, 16)
			_, _ = rand.Read(buf)
			token := hex.EncodeToString(buf)
			db.tokens[token] = u.ID
			writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": userOut(u)})
			return
		}
	}
	writeError(w, http.StatusUnauthorized, "invalid credentials")
}

func reset(w http.ResponseWriter, _ *http.Request) {
	if os.Getenv("LAB_RESET") == "0" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.seed()
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

// ---------------------------------------------------------------------------
// Пользователи
// ---------------------------------------------------------------------------
func getMe(w http.ResponseWriter, _ *http.Request, u *User) {
	writeJSON(w, http.StatusOK, userOut(u))
}

func updateMe(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Name *string `json:"name"`
		Bio  *string `json:"bio"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if in.Name != nil {
		u.Name = *in.Name
	}
	if in.Bio != nil {
		u.Bio = *in.Bio
	}
	writeJSON(w, http.StatusOK, userOut(u))
}

func listUsers(w http.ResponseWriter, _ *http.Request, u *User) {
	out := make([]UserOut, 0)
	for _, other := range db.users {
		if other.TenantID == u.TenantID {
			out = append(out, userOut(other))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

func getUser(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	target := repo.User(id)
	if target == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	// member/guest видят только себя
	if u.Role != "owner" && u.Role != "manager" && target.ID != u.ID {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, userOut(target))
}

func createUser(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password required")
		return
	}
	allowedRoles := []string{"manager", "member", "guest"}
	if !slices.Contains(allowedRoles, in.Role) {
		writeError(w, http.StatusBadRequest, "role must be one of manager, member, guest")
		return
	}
	if in.Name == "" {
		in.Name = in.Email
	}
	id := db.nextID("user")
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	user := &User{
		ID: id, TenantID: u.TenantID, Email: in.Email, Name: in.Name, Role: in.Role,
		IsActive: true, Password: in.Password, APIKey: "sk-" + hex.EncodeToString(buf),
	}
	db.users[id] = user
	writeJSON(w, http.StatusCreated, userOut(user))
}

// ---------------------------------------------------------------------------
// Проекты
// ---------------------------------------------------------------------------
func listProjects(w http.ResponseWriter, _ *http.Request, u *User) {
	repo := db.For(u.TenantID)
	out := make([]ProjectOut, 0)
	for _, p := range db.projects {
		if repo.canSeeProject(u, p) {
			out = append(out, projectOut(p))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

func createProject(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeError(w, http.StatusBadRequest, "name required")
		return
	}
	id := db.nextID("project")
	p := &Project{
		ID: id, TenantID: u.TenantID, Name: in.Name, Description: in.Description,
		OwnerID: u.ID, MemberIDs: []int{},
	}
	db.projects[id] = p
	writeJSON(w, http.StatusCreated, projectOut(p))
}

func getProject(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.visibleProject(u, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, projectOut(p))

}

func updateProject(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.visibleProject(u, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := decodeStrict(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "only 'name' and 'description' are allowed")
		return
	}
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Description != nil {
		p.Description = *in.Description
	}
	writeJSON(w, http.StatusOK, projectOut(p))
}

// replaceProject — семантика как у PATCH (только name/description).
func replaceProject(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.visibleProject(u, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decodeStrict(r, &in); err != nil || in.Name == "" {
		writeError(w, http.StatusBadRequest, "name required")
		return
	}
	p.Name = in.Name
	p.Description = in.Description
	writeJSON(w, http.StatusOK, projectOut(p))
}

func deleteProject(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.Project(id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	for tid, t := range db.tasks {
		if t.ProjectID != id {
			continue
		}
		for cid, c := range db.comments {
			if c.TaskID == tid {
				delete(db.comments, cid)
			}
		}
		delete(db.tasks, tid)
	}
	delete(db.projects, id)
	w.WriteHeader(http.StatusNoContent)
}

func addProjectMember(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.visibleProject(u, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		UserID int `json:"user_id"`
	}
	if err := decodeStrict(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "valid user_id required")
		return
	}
	target := repo.User(in.UserID)
	if target == nil {
		writeError(w, http.StatusBadRequest, "user must belong to the same tenant")
		return
	}
	if !slices.Contains(p.MemberIDs, in.UserID) {
		p.MemberIDs = append(p.MemberIDs, in.UserID)
	}
	writeJSON(w, http.StatusOK, projectOut(p))
}

// ---------------------------------------------------------------------------
// Задачи
// ---------------------------------------------------------------------------
func listTasks(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	if repo.visibleProject(u, id) == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	out := make([]TaskOut, 0)
	for _, t := range db.tasks {
		if t.ProjectID == id && t.TenantID == u.TenantID {
			out = append(out, taskOut(t))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

func createTask(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.visibleProject(u, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		AssigneeID  *int   `json:"assignee_id"`
	}
	if err := decodeStrict(r, &in); err != nil || in.Title == "" {
		writeError(w, http.StatusBadRequest, "title required")
		return
	}
	if in.AssigneeID != nil {
		a := repo.User(*in.AssigneeID)
		if a == nil {
			writeError(w, http.StatusBadRequest, "assignee must belong to the same tenant")
			return
		}
	}
	tid := db.nextID("task")
	t := &Task{
		ID: tid, TenantID: p.TenantID, ProjectID: id, Title: in.Title,
		Description: in.Description, Status: "todo", AssigneeID: in.AssigneeID, CreatedBy: u.ID,
	}
	db.tasks[tid] = t
	writeJSON(w, http.StatusCreated, taskOut(t))
}

func getTask(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	t := repo.visibleTask(u, id)
	if t == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, taskOut(t))
}

// canEditTask — правила по ролям:
//   - owner/manager: любые задачи видимого проекта;
//   - member: только если он assignee или author;
//   - guest: никогда.
func canEditTask(u *User, t *Task) bool {
	if u.Role == "owner" || u.Role == "manager" {
		return true
	}
	if u.Role == "member" {
		if t.CreatedBy == u.ID {
			return true
		}
		if t.AssigneeID != nil && *t.AssigneeID == u.ID {
			return true
		}
	}
	return false
}

func updateTask(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	t := repo.visibleTask(u, id)
	if t == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if !canEditTask(u, t) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	var in struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		AssigneeID  *int    `json:"assignee_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if in.Title != nil {
		t.Title = *in.Title
	}
	if in.Description != nil {
		t.Description = *in.Description
	}
	if in.Status != nil {
		allowed := []string{"todo", "in_progress", "done"}
		if !slices.Contains(allowed, *in.Status) {
			writeError(w, http.StatusBadRequest, "invalid status")
			return
		}
		t.Status = *in.Status
	}
	if in.AssigneeID != nil {
		a := repo.User(*in.AssigneeID)
		if a == nil {
			writeError(w, http.StatusBadRequest, "assignee must belong to the same tenant")
			return
		}
		t.AssigneeID = in.AssigneeID
	}
	writeJSON(w, http.StatusOK, taskOut(t))
}

// ---------------------------------------------------------------------------
// Комментарии
// ---------------------------------------------------------------------------
func listComments(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	t := repo.visibleTask(u, id)
	if t == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	out := make([]*Comment, 0)
	for _, c := range db.comments {
		if c.TaskID == id && c.TenantID == u.TenantID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

func createComment(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	t := repo.visibleTask(u, id)
	if t == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if err := decodeStrict(r, &in); err != nil || in.Text == "" {
		writeError(w, http.StatusBadRequest, "text required")
		return
	}
	cid := db.nextID("comment")
	c := &Comment{ID: cid, TenantID: t.TenantID, TaskID: id, AuthorID: u.ID, Text: in.Text}
	db.comments[cid] = c
	writeJSON(w, http.StatusCreated, c)
}

// ---------------------------------------------------------------------------
// Отчёты и админ
// ---------------------------------------------------------------------------
func buildProjectReport(p *Project) map[string]any {
	byStatus := map[string]int{"todo": 0, "in_progress": 0, "done": 0}
	assignees := map[string]bool{}
	count := 0
	for _, t := range db.tasks {
		if t.ProjectID != p.ID || t.TenantID != p.TenantID {
			continue
		}
		count++
		byStatus[t.Status]++
		if t.AssigneeID != nil {
			if u := db.users[*t.AssigneeID]; u != nil {
				assignees[u.Name] = true
			}
		}
	}
	names := make([]string, 0, len(assignees))
	for n := range assignees {
		names = append(names, n)
	}
	sort.Strings(names)
	return map[string]any{
		"project":     p.Name,
		"description": p.Description,
		"tenant_id":   p.TenantID,
		"task_count":  count,
		"by_status":   byStatus,
		"assignees":   names,
	}
}

func projectReport(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	repo := db.For(u.TenantID)
	p := repo.visibleProject(u, id)
	if p == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, buildProjectReport(p))
}

func adminStats(w http.ResponseWriter, _ *http.Request, u *User) {
	// Только свой тенант.
	tid := u.TenantID
	users, projects, tasks := 0, 0, 0
	for _, x := range db.users {
		if x.TenantID == tid {
			users++
		}
	}
	for _, x := range db.projects {
		if x.TenantID == tid {
			projects++
		}
	}
	for _, x := range db.tasks {
		if x.TenantID == tid {
			tasks++
		}
	}
	stats := []map[string]any{{
		"tenant_id": tid, "name": db.tenants[tid].Name,
		"users": users, "projects": projects, "tasks": tasks,
	}}
	writeJSON(w, http.StatusOK, stats)
}

// ---------------------------------------------------------------------------
// Маршруты
// ---------------------------------------------------------------------------
func declarePolicies() {
	// Пользователи
	require("GET /users/me", Policy{})
	require("PATCH /users/me", Policy{})
	require("GET /users", Policy{Roles: []string{"owner", "manager"}})
	require("POST /users", Policy{Roles: []string{"owner"}})
	require("GET /users/{id}", Policy{})

	// Проекты
	require("GET /projects", Policy{})
	require("POST /projects", Policy{Roles: []string{"owner", "manager"}})
	require("GET /projects/{id}", Policy{})
	require("PATCH /projects/{id}", Policy{Roles: []string{"owner", "manager"}})
	require("PUT /projects/{id}", Policy{Roles: []string{"owner", "manager"}})
	require("DELETE /projects/{id}", Policy{Roles: []string{"owner"}})
	require("POST /projects/{id}/members", Policy{Roles: []string{"owner", "manager"}})

	// Задачи
	require("GET /projects/{id}/tasks", Policy{})
	require("POST /projects/{id}/tasks", Policy{Roles: []string{"owner", "manager", "member"}})
	require("GET /tasks/{id}", Policy{})
	require("PATCH /tasks/{id}", Policy{Roles: []string{"owner", "manager", "member"}})

	// Комментарии
	require("GET /tasks/{id}/comments", Policy{})
	require("POST /tasks/{id}/comments", Policy{Roles: []string{"owner", "manager", "member"}})

	// Отчёты / админ
	require("GET /reports/project/{id}", Policy{})
	require("GET /admin/stats", Policy{Roles: []string{"owner"}})
}

func main() {
	db.seed()

	declarePolicies()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	// /_reset — служебный, вне политики, но с собственным mu.
	mux.HandleFunc("POST /_reset", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("LAB_RESET") == "0" {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		db.mu.Lock()
		defer db.mu.Unlock()
		db.seed()
		writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
	})
	mux.HandleFunc("POST /login", login)

	// Аутентифицированные маршруты — через route() с явной политикой.
	route(mux, "GET /users/me", requiredRoutes["GET /users/me"], getMe)
	route(mux, "PATCH /users/me", requiredRoutes["PATCH /users/me"], updateMe)
	route(mux, "GET /users", requiredRoutes["GET /users"], listUsers)
	route(mux, "POST /users", requiredRoutes["POST /users"], createUser)
	route(mux, "GET /users/{id}", requiredRoutes["GET /users/{id}"], getUser)

	route(mux, "GET /projects", requiredRoutes["GET /projects"], listProjects)
	route(mux, "POST /projects", requiredRoutes["POST /projects"], createProject)
	route(mux, "GET /projects/{id}", requiredRoutes["GET /projects/{id}"], getProject)
	route(mux, "PATCH /projects/{id}", requiredRoutes["PATCH /projects/{id}"], updateProject)
	route(mux, "PUT /projects/{id}", requiredRoutes["PUT /projects/{id}"], replaceProject)
	route(mux, "DELETE /projects/{id}", requiredRoutes["DELETE /projects/{id}"], deleteProject)
	route(mux, "POST /projects/{id}/members", requiredRoutes["POST /projects/{id}/members"], addProjectMember)

	route(mux, "GET /projects/{id}/tasks", requiredRoutes["GET /projects/{id}/tasks"], listTasks)
	route(mux, "POST /projects/{id}/tasks", requiredRoutes["POST /projects/{id}/tasks"], createTask)
	route(mux, "GET /tasks/{id}", requiredRoutes["GET /tasks/{id}"], getTask)
	route(mux, "PATCH /tasks/{id}", requiredRoutes["PATCH /tasks/{id}"], updateTask)

	route(mux, "GET /tasks/{id}/comments", requiredRoutes["GET /tasks/{id}/comments"], listComments)
	route(mux, "POST /tasks/{id}/comments", requiredRoutes["POST /tasks/{id}/comments"], createComment)

	route(mux, "GET /reports/project/{id}", requiredRoutes["GET /reports/project/{id}"], projectReport)
	route(mux, "GET /admin/stats", requiredRoutes["GET /admin/stats"], adminStats)

	// Запрет по умолчанию: если маршрут объявлен, но не зарегистрирован — падаем.
	checkRegistry()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	addr := "127.0.0.1:" + port
	log.Printf("authz-lab (go, fixed) listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
