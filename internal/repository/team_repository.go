package repository

import (
	"errors"

	"github.com/thaihmcsp/golang-capstone/internal/models"
	"gorm.io/gorm"
)

type TeamRepository struct{ db *gorm.DB }

func NewTeamRepository(db *gorm.DB) *TeamRepository      { return &TeamRepository{db: db} }
func (r *TeamRepository) Create(team *models.Team) error { return r.db.Create(team).Error }
func (r *TeamRepository) AddMembership(m *models.TeamMembership) error {
	return r.db.Where(models.TeamMembership{TeamID: m.TeamID, UserID: m.UserID}).Assign(models.TeamMembership{Role: m.Role}).FirstOrCreate(m).Error
}
func (r *TeamRepository) RemoveMembership(teamID, userID uint) error {
	return r.db.Where("team_id = ? AND user_id = ?", teamID, userID).Delete(&models.TeamMembership{}).Error
}
func (r *TeamRepository) FindByID(id uint) (*models.Team, error) {
	var t models.Team
	err := r.db.First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &t, err
}
func (r *TeamRepository) ListForUser(userID uint) ([]models.Team, error) {
	var teams []models.Team
	err := r.db.Joins("JOIN team_memberships tm ON tm.team_id = teams.id").Where("tm.user_id = ?", userID).Order("teams.id asc").Find(&teams).Error
	return teams, err
}
func (r *TeamRepository) IsManagerOfTeam(userID, teamID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.TeamMembership{}).Where("team_id = ? AND user_id = ? AND role = ?", teamID, userID, models.RoleManager).Count(&count).Error
	return count > 0, err
}
func (r *TeamRepository) IsInSameTeam(managerID, userID uint) (bool, error) {
	var count int64
	err := r.db.Raw(`SELECT COUNT(*) FROM team_memberships manager_tm JOIN team_memberships user_tm ON user_tm.team_id = manager_tm.team_id WHERE manager_tm.user_id = ? AND manager_tm.role = ? AND user_tm.user_id = ?`, managerID, models.RoleManager, userID).Scan(&count).Error
	return count > 0, err
}
func (r *TeamRepository) TeamMemberIDs(teamID uint) ([]uint, error) {
	var ids []uint
	return ids, r.db.Model(&models.TeamMembership{}).Where("team_id = ?", teamID).Pluck("user_id", &ids).Error
}
func (r *TeamRepository) ManagedMemberOwnerIDs(managerID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Raw(`SELECT DISTINCT member_tm.user_id FROM team_memberships manager_tm JOIN team_memberships member_tm ON member_tm.team_id = manager_tm.team_id WHERE manager_tm.user_id = ? AND manager_tm.role = ? AND member_tm.user_id <> ?`, managerID, models.RoleManager, managerID).Scan(&ids).Error
	return ids, err
}
