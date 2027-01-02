package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repository Adapter
}

func NewUserService(repository Adapter) *Service {
	return &Service{repository: repository}
}

func (s Service) getUser(ctx context.Context, emailInput string) (Entity, error) {
	u, err := s.repository.GetByEmail(ctx, emailInput)
	if err != nil {
		return Entity{}, err
	}
	return normalizeLegacy(u), nil
}

// getKnownUser trata email desconhecido (ex.: JWT de usuário já removido) como
// usuário vazio, sem permissão nenhuma. Falha do banco volta como erro, para
// que nenhuma checagem de acesso seja pulada quando ele está fora do ar.
func (s Service) getKnownUser(ctx context.Context, emailInput string) (Entity, error) {
	u, err := s.getUser(ctx, emailInput)
	var notFound *errorutils.NotFoundError
	if errors.As(err, &notFound) {
		return Entity{}, nil
	}
	return u, err
}

// Register cria um novo usuário a partir de uma senha em texto puro,
// recebida sobre uma sessão já autenticada de um admin (POST /users). O hash
// é calculado aqui, nunca pelo chamador.
func (s Service) Register(ctx context.Context, emailInput, password string, owner bool, grants []Grant) error {
	if _, err := s.repository.GetByEmail(ctx, emailInput); err == nil {
		return errorutils.NewConflictError("user")
	}
	if err := ValidateGrants(owner, grants); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if grants == nil {
		grants = []Grant{}
	}

	return s.repository.Create(ctx, Entity{
		ID:                 uuid.New(),
		Email:              emailInput,
		PasswordHash:       string(hash),
		Owner:              owner,
		Grants:             grants,
		CreatedAt:          time.Now(),
		MustChangePassword: true,
	})
}

// ValidateGrants recusa papel fora de viewer, writer e admin, project inválido e grant repetido.
func ValidateGrants(owner bool, grants []Grant) error {
	if owner && len(grants) > 0 {
		return errorutils.NewValidationError("owner has no grants")
	}
	seen := map[string]bool{}
	for _, grant := range grants {
		if !validProject(grant.Project) || !IsValidGrantRole(grant.Role) || seen[grant.Project] {
			return errorutils.NewValidationError("invalid grant")
		}
		seen[grant.Project] = true
	}
	return nil
}

// Authenticate compara a senha em texto puro contra o hash persistido.
// Nunca revela se o email existe: qualquer falha (email não encontrado ou
// senha incorreta) retorna false.
func (s Service) Authenticate(ctx context.Context, emailInput, password string) bool {
	u, err := s.repository.GetByEmail(ctx, emailInput)
	if err != nil {
		return false
	}

	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

func (s Service) Remove(ctx context.Context, emailInput string) error {
	return s.repository.Delete(ctx, emailInput)
}

func (s Service) List(ctx context.Context) ([]Entity, error) {
	users, err := s.repository.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		users[i] = normalizeLegacy(users[i])
	}
	return users, nil
}

func (s Service) GetByEmail(ctx context.Context, emailInput string) (Entity, error) {
	return s.getUser(ctx, emailInput)
}

// UpdateAccess altera o papel e os projects liberados para um usuário já
// existente — nunca a senha (troca de senha é fora de escopo, spec 003 §2).
func (s Service) UpdateAccess(ctx context.Context, emailInput string, owner bool, grants []Grant) error {
	if err := ValidateGrants(owner, grants); err != nil {
		return err
	}
	if grants == nil {
		grants = []Grant{}
	}
	return s.repository.Update(ctx, Entity{
		Email:  emailInput,
		Owner:  owner,
		Grants: grants,
	})
}

// RoleOnProject devolve o papel da conta naquele project.
func (s Service) RoleOnProject(ctx context.Context, emailInput, project string) (string, error) {
	u, err := s.getKnownUser(ctx, emailInput)
	if err != nil {
		return "", err
	}
	return u.RoleOnProject(project), nil
}

// GrantAdmin grava o grant admin daquele project, preservando os outros grants.
func (s Service) GrantAdmin(ctx context.Context, emailInput, project string) error {
	u, err := s.getUser(ctx, emailInput)
	if err != nil {
		return err
	}
	if u.Owner {
		return nil
	}
	for i, grant := range u.Grants {
		if grant.Project == project {
			u.Grants[i].Role = GrantAdmin
			return s.repository.Update(ctx, u)
		}
	}
	u.Grants = append(u.Grants, Grant{Project: project, Role: GrantAdmin})
	return s.repository.Update(ctx, u)
}

// MigrateLegacyUsers regrava conta admin, member ou sem papel. Conta já migrada fica como está.
func (s Service) MigrateLegacyUsers(ctx context.Context) error {
	users, err := s.repository.ListAll(ctx)
	if err != nil {
		return err
	}
	for _, stored := range users {
		if !stored.Legacy && stored.Role == "" {
			continue
		}
		migrated := normalizeLegacy(stored)
		migrated.Legacy = false
		if err := s.repository.Update(ctx, migrated); err != nil {
			return fmt.Errorf("migrate user %s: %w", stored.Email, err)
		}
	}
	return nil
}

// RequirePasswordChange força emailInput a trocar a senha no próximo login —
// usado por um admin para migrar contas criadas antes desta feature existir
// (sem MustChangePassword persistido) ou após suspeita de senha
// comprometida.
func (s Service) RequirePasswordChange(ctx context.Context, emailInput string) error {
	return s.repository.RequirePasswordChange(ctx, emailInput)
}

// IsAdmin é usado para gatilhar as rotas de gestão de usuários (POST/DELETE/
// GET/PATCH /users) a quem tem o papel admin. Um email desconhecido (JWT de
// um usuário já removido, por exemplo) não é admin.
func (s Service) IsAdmin(ctx context.Context, emailInput string) (bool, error) {
	u, err := s.getKnownUser(ctx, emailInput)
	if err != nil {
		return false, err
	}
	return u.Owner, nil
}

// HasProjectAccess satisfaz featureflag.ProjectAccessChecker: admin acessa
// qualquer project; member só os que estiverem em Entity.Projects. Um email
// desconhecido (mesmo motivo de IsAdmin) não tem acesso a nada.
func (s Service) HasProjectAccess(ctx context.Context, emailInput, project string) (bool, error) {
	u, err := s.getKnownUser(ctx, emailInput)
	if err != nil {
		return false, err
	}
	return u.HasProjectAccess(project), nil
}

func (s Service) CanOpenProject(ctx context.Context, emailInput string) (bool, error) {
	u, err := s.getKnownUser(ctx, emailInput)
	if err != nil {
		return false, err
	}
	return u.CanOpenProject(), nil
}

func (s Service) IsOwner(ctx context.Context, emailInput string) (bool, error) {
	return s.IsAdmin(ctx, emailInput)
}

// Seed insere um hash já pronto (vindo de ADMIN_USERS), sem passar por
// GenerateFromPassword — usado só pelo bootstrap do primeiro usuário, nunca
// pela API de criação via POST /users. O usuário semeado é sempre admin: é
// ele quem vai criar/gerenciar os demais usuários e conceder acesso a
// projects.
func (s Service) Seed(ctx context.Context, emailInput, passwordHashInput string) error {
	return s.repository.Create(ctx, Entity{
		ID:                 uuid.New(),
		Email:              emailInput,
		PasswordHash:       passwordHashInput,
		Owner:              true,
		Grants:             []Grant{},
		CreatedAt:          time.Now(),
		MustChangePassword: true,
	})
}

func (s Service) SeedFirstAdmins(ctx context.Context, passwordHashByEmail map[string]string) error {
	existing, err := s.List(ctx)
	if err != nil {
		return fmt.Errorf("check existing users: %w", err)
	}
	if len(existing) > 0 {
		return nil
	}

	for email, passwordHash := range passwordHashByEmail {
		if err := s.Seed(ctx, email, passwordHash); err != nil {
			return fmt.Errorf("seed admin user %s: %w", email, err)
		}
	}
	return nil
}

// MustChangePassword reporta se emailInput precisa trocar a senha antes de
// acessar o resto do sistema (Entity.MustChangePassword). Um email
// desconhecido não precisa trocar senha; quem barra esse caso são IsAdmin e
// HasProjectAccess.
func (s Service) MustChangePassword(ctx context.Context, emailInput string) (bool, error) {
	u, err := s.getKnownUser(ctx, emailInput)
	if err != nil {
		return false, err
	}
	return u.MustChangePassword, nil
}

// ChangePassword troca a senha do próprio usuário autenticado — exige a
// senha atual (evita que uma sessão sequestrada troque a senha sem conhecer
// a original) e valida a nova senha contra ValidatePassword. Usado tanto
// pelo fluxo de primeiro login (MustChangePassword) quanto por uma troca de
// senha voluntária.
func (s Service) ChangePassword(ctx context.Context, emailInput, currentPassword, newPassword string) error {
	u, err := s.repository.GetByEmail(ctx, emailInput)
	if err != nil {
		return err
	}

	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(currentPassword)) != nil {
		return errorutils.NewValidationError("current password is incorrect")
	}

	if err := ValidatePassword(newPassword); err != nil {
		return err
	}

	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(newPassword)) == nil {
		return errorutils.NewValidationError("new password must be different from the current password")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repository.UpdatePassword(ctx, emailInput, string(hash))
}
