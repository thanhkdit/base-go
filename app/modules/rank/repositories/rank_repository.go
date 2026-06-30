package repositories

import (
	"go-base-api/app/modules/rank/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type RankRepository struct {
	*repositories.BaseRepository[models.Rank]
}

// NewRankRepository initializes a new RankRepository.
func NewRankRepository(db *gorm.DB) *RankRepository {
	return &RankRepository{
		BaseRepository: repositories.NewBaseRepository[models.Rank](db),
	}
}

func (r *RankRepository) GetUserRank(id uint) (interface{}, error) {
	var results interface{}
	err := r.DB.Raw(
		`SELECT
			users_affiliates.id, users_affiliates.firstname, users_affiliates.lastname, users_affiliates.dinos_point_rank, users_affiliates.dinos_point,
			rank.rank_id, rank.rank_name, rank.image,
			(SELECT COUNT(*) FROM users_affiliates ua2 WHERE ua2.dinos_point_rank > users_affiliates.dinos_point_rank)+1) AS position
		FROM
			users_affiliates
		INNER JOIN rank ON users_affiliates.dinos_point_rank BETWEEN rank.start_point_rank AND rank.end_point_rank
		WHERE users_affiliates.id = ?
		LIMIT 1`,
		id,
	).Scan(&results)

	if err != nil {
		return nil, err.Error
	}

	return results, nil
}
