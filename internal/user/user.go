package user

import (
	"regexp"
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"

	GrantViewer = "viewer"
	GrantWriter = "writer"
	GrantAdmin  = "admin"
)

var projectPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// IsValidRole reports whether role is a legacy account role.
func IsValidRole(role string) bool {
	return role == RoleAdmin || role == RoleMember
}

// IsValidGrantRole reports whether role is a project grant.
func IsValidGrantRole(role string) bool {
	return role == GrantViewer || role == GrantWriter || role == GrantAdmin
}

// Grant é o papel de uma conta num project.
type Grant struct {
	Project string `json:"project" bson:"project"`
	Role    string `json:"role" bson:"role"`
}

type Entity struct {
	// ID vira o próprio _id do documento no MongoDB (bson:"_id") — evita o
	// ObjectId redundante que o driver geraria por conta própria, já que já
	// temos um identificador único gerado na aplicação (uuid.New()).
	ID           uuid.UUID `json:"id" bson:"_id"`
	Email        string    `json:"email" bson:"email"`
	PasswordHash string    `json:"-" bson:"password_hash"`
	Owner        bool      `json:"owner" bson:"owner"`
	Grants       []Grant   `json:"grants" bson:"grants"`
	// Role e Projects só existem para ler conta antiga. A resposta HTTP não os devolve.
	Role     string   `json:"-" bson:"role,omitempty"`
	Projects []string `json:"-" bson:"projects,omitempty"`
	// Legacy marca conta ainda gravada com role/projects. Não vai para o disco nem para a API.
	Legacy             bool      `json:"-" bson:"-"`
	CreatedAt          time.Time `json:"created_at" bson:"created_at"`
	MustChangePassword bool      `json:"must_change_password" bson:"must_change_password"`
}

// normalizeLegacy traduz conta antiga na leitura, sem gravar.
// admin ou papel vazio vira owner. member vira writer em cada project antigo.
func normalizeLegacy(e Entity) Entity {
	if !e.Legacy && e.Role == "" {
		if e.Grants == nil {
			e.Grants = []Grant{}
		}
		return e
	}
	if e.Role == RoleMember {
		e.Owner = false
		e.Grants = make([]Grant, 0, len(e.Projects))
		for _, project := range e.Projects {
			e.Grants = append(e.Grants, Grant{Project: project, Role: GrantWriter})
		}
	} else {
		e.Owner = true
		e.Grants = []Grant{}
	}
	e.Role = ""
	e.Projects = nil
	e.Legacy = false
	return e
}

func (e Entity) HasProjectAccess(project string) bool {
	if e.Owner {
		return true
	}
	return e.RoleOnProject(project) != ""
}

// RoleOnProject devolve o grant daquele project. Owner devolve GrantAdmin,
// porque o owner faz a escrita completa em qualquer project.
func (e Entity) RoleOnProject(project string) string {
	if e.Owner {
		return GrantAdmin
	}
	for _, grant := range e.Grants {
		if grant.Project == project {
			return grant.Role
		}
	}
	return ""
}

func (e Entity) CanOpenProject() bool {
	if e.Owner {
		return true
	}
	for _, grant := range e.Grants {
		if grant.Role == GrantWriter || grant.Role == GrantAdmin {
			return true
		}
	}
	return false
}

func (e Entity) IsProjectAdmin(project string) bool {
	return e.RoleOnProject(project) == GrantAdmin
}

func (e Entity) AdminProjects() []string {
	if e.Owner {
		return nil
	}
	projects := make([]string, 0)
	for _, grant := range e.Grants {
		if grant.Role == GrantAdmin {
			projects = append(projects, grant.Project)
		}
	}
	return projects
}

func (e Entity) ManagesUsers() bool {
	return e.Owner || len(e.AdminProjects()) > 0
}

func validProject(project string) bool {
	return projectPattern.MatchString(project)
}
