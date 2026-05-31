package service

import (
	"context"
	"errors"

	"github.com/thaihmcsp/golang-capstone/internal/events"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/repository"
)

type EventPublisher interface {
	Publish(ctx context.Context, exchange string, event events.Event) error
}

type TeamService struct {
	teams     *repository.TeamRepository
	users     *repository.UserRepository
	cache     *CacheService
	publisher EventPublisher
}

func NewTeamService(teams *repository.TeamRepository, users *repository.UserRepository, cache *CacheService, publisher EventPublisher) *TeamService {
	return &TeamService{teams: teams, users: users, cache: cache, publisher: publisher}
}
func (s *TeamService) Create(ctx context.Context, actor models.User, name string) (*models.Team, error) {
	if actor.Role != models.RoleManager {
		return nil, errors.New("only managers can create teams")
	}
	if name == "" {
		return nil, errors.New("team name is required")
	}
	team := &models.Team{Name: name, MainManagerID: actor.ID}
	if err := s.teams.Create(team); err != nil {
		return nil, err
	}
	if err := s.teams.AddMembership(&models.TeamMembership{TeamID: team.ID, UserID: actor.ID, Role: models.RoleManager}); err != nil {
		return nil, err
	}
	s.cache.InvalidateTeam(ctx, team.ID)
	_ = s.publisher.Publish(ctx, events.ExchangeTeam, events.New(events.TeamCreated, actor.ID, "team", team.ID, map[string]any{"name": team.Name}))
	return team, nil
}
func (s *TeamService) List(userID uint) ([]models.Team, error) { return s.teams.ListForUser(userID) }
func (s *TeamService) AddUser(ctx context.Context, actor models.User, teamID, userID uint, role models.UserRole) error {
	team, err := s.teams.FindByID(teamID)
	if err != nil {
		return err
	}
	if team == nil {
		return errors.New("team not found")
	}
	if role == models.RoleManager && team.MainManagerID != actor.ID {
		return errors.New("only main manager can add managers")
	}
	isManager, err := s.teams.IsManagerOfTeam(actor.ID, teamID)
	if err != nil {
		return err
	}
	if !isManager {
		return errors.New("only team managers can manage members")
	}
	user, err := s.users.FindByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}
	if role != models.RoleManager && role != models.RoleMember {
		return errors.New("role must be manager or member")
	}
	if err := s.teams.AddMembership(&models.TeamMembership{TeamID: teamID, UserID: userID, Role: role}); err != nil {
		return err
	}
	s.cache.InvalidateTeam(ctx, teamID)
	eventType := events.MemberAdded
	if role == models.RoleManager {
		eventType = events.ManagerAdded
	}
	_ = s.publisher.Publish(ctx, events.ExchangeTeam, events.New(eventType, actor.ID, "team", teamID, map[string]any{"user_id": userID, "role": role}))
	return nil
}
func (s *TeamService) RemoveUser(ctx context.Context, actor models.User, teamID, userID uint, role models.UserRole) error {
	team, err := s.teams.FindByID(teamID)
	if err != nil {
		return err
	}
	if team == nil {
		return errors.New("team not found")
	}
	if role == models.RoleManager && team.MainManagerID != actor.ID {
		return errors.New("only main manager can remove managers")
	}
	isManager, err := s.teams.IsManagerOfTeam(actor.ID, teamID)
	if err != nil {
		return err
	}
	if !isManager {
		return errors.New("only team managers can manage members")
	}
	if userID == team.MainManagerID {
		return errors.New("cannot remove main manager")
	}
	if err := s.teams.RemoveMembership(teamID, userID); err != nil {
		return err
	}
	s.cache.InvalidateTeam(ctx, teamID)
	eventType := events.MemberRemoved
	if role == models.RoleManager {
		eventType = events.ManagerRemoved
	}
	_ = s.publisher.Publish(ctx, events.ExchangeTeam, events.New(eventType, actor.ID, "team", teamID, map[string]any{"user_id": userID, "role": role}))
	return nil
}
func (s *TeamService) OversightOwnerIDs(managerID uint) ([]uint, error) {
	return s.teams.ManagedMemberOwnerIDs(managerID)
}
func (s *TeamService) IsManagerOverUser(managerID, userID uint) (bool, error) {
	return s.teams.IsInSameTeam(managerID, userID)
}
