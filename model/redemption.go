package model

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"

	"gorm.io/gorm"
)

type Redemption struct {
	Id            int            `json:"id"`
	UserId        int            `json:"user_id"`
	Key           string         `json:"key" gorm:"type:char(32);uniqueIndex"`
	Status        int            `json:"status" gorm:"default:1"`
	Name          string         `json:"name" gorm:"index"`
	Quota         int            `json:"quota" gorm:"default:100"`
	CreatedTime   int64          `json:"created_time" gorm:"bigint"`
	RedeemedTime  int64          `json:"redeemed_time" gorm:"bigint"`
	Count         int            `json:"count" gorm:"-:all"` // only for api request
	UsedUserId    int            `json:"used_user_id"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
	ExpiredTime   int64          `json:"expired_time" gorm:"bigint"`               // 过期时间，0 表示不过期
	AgentId       int            `json:"agent_id" gorm:"type:int;default:0;index"` // 归属代理的 user_id，0 表示未归属，仅用于统计对账
	AllocatedTime int64          `json:"allocated_time" gorm:"bigint;default:0"`   // 划拨时间（Unix 秒）
}

// GetAllRedemptions 兑换码列表。agentId>=0 时按归属代理过滤(0=未归属)，agentId<0 表示不过滤。
func GetAllRedemptions(startIdx int, num int, agentId int) (redemptions []*Redemption, total int64, err error) {
	// 开始事务
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	countQuery := tx.Model(&Redemption{})
	findQuery := tx.Model(&Redemption{})
	if agentId >= 0 {
		countQuery = countQuery.Where("agent_id = ?", agentId)
		findQuery = findQuery.Where("agent_id = ?", agentId)
	}

	// 获取总数
	err = countQuery.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// 获取分页数据
	err = findQuery.Order("id desc").Limit(num).Offset(startIdx).Find(&redemptions).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// 提交事务
	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return redemptions, total, nil
}

// SearchRedemptions 兑换码搜索。agentId>=0 时按归属代理过滤，agentId<0 表示不过滤。
func SearchRedemptions(keyword string, startIdx int, num int, agentId int) (redemptions []*Redemption, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Build query based on keyword type
	query := tx.Model(&Redemption{})
	if agentId >= 0 {
		query = query.Where("agent_id = ?", agentId)
	}

	// Only try to convert to ID if the string represents a valid integer
	if id, err := strconv.Atoi(keyword); err == nil {
		query = query.Where("id = ? OR name LIKE ?", id, keyword+"%")
	} else {
		query = query.Where("name LIKE ?", keyword+"%")
	}

	// Get total count
	err = query.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// Get paginated data
	err = query.Order("id desc").Limit(num).Offset(startIdx).Find(&redemptions).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return redemptions, total, nil
}

func GetRedemptionById(id int) (*Redemption, error) {
	if id == 0 {
		return nil, errors.New("id 为空！")
	}
	redemption := Redemption{Id: id}
	var err error = nil
	err = DB.First(&redemption, "id = ?", id).Error
	return &redemption, err
}

// Redeem 兑换码充值。callerIp 为兑换用户的 IP，写入充值日志的审计信息。
func Redeem(key string, userId int, callerIp string) (quota int, err error) {
	if key == "" {
		return 0, errors.New("未提供兑换码")
	}
	if userId == 0 {
		return 0, errors.New("无效的 user id")
	}
	redemption := &Redemption{}
	agentBound := false // 本次兑换是否把用户归属到了卡密所属代理

	keyCol := "`key`"
	if common.UsingPostgreSQL {
		keyCol = `"key"`
	}
	common.RandomSleep()
	err = DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Set("gorm:query_option", "FOR UPDATE").Where(keyCol+" = ?", key).First(redemption).Error
		if err != nil {
			return errors.New("无效的兑换码")
		}
		if redemption.Status != common.RedemptionCodeStatusEnabled {
			return errors.New("该兑换码已被使用")
		}
		if redemption.ExpiredTime != 0 && redemption.ExpiredTime < common.GetTimestamp() {
			return errors.New("该兑换码已过期")
		}
		// 代理卡密的归属规则：无归属的用户兑换后归属该代理；已归属其他代理的用户不能兑换
		if redemption.AgentId != 0 && redemption.AgentId != userId {
			var u User
			if err := tx.Select("id", "agent_id").Where("id = ?", userId).First(&u).Error; err != nil {
				return err
			}
			if u.AgentId == 0 {
				if err := tx.Model(&User{}).Where("id = ? AND agent_id = 0", userId).Update("agent_id", redemption.AgentId).Error; err != nil {
					return err
				}
				agentBound = true
			} else if u.AgentId != redemption.AgentId {
				return ErrRedeemAgentMismatch
			}
		}
		err = tx.Model(&User{}).Where("id = ?", userId).Update("quota", gorm.Expr("quota + ?", redemption.Quota)).Error
		if err != nil {
			return err
		}
		redemption.RedeemedTime = common.GetTimestamp()
		redemption.Status = common.RedemptionCodeStatusUsed
		redemption.UsedUserId = userId
		err = tx.Save(redemption).Error
		return err
	})
	if err != nil {
		common.SysError("redemption failed: " + err.Error())
		if errors.Is(err, ErrRedeemAgentMismatch) {
			return 0, ErrRedeemAgentMismatch
		}
		return 0, ErrRedeemFailed
	}
	extra := map[string]interface{}{
		"redemption_id": redemption.Id,
	}
	if redemption.AgentId != 0 {
		agentName, _ := GetUsernameById(redemption.AgentId, false)
		extra["agent_id"] = redemption.AgentId
		extra["agent_username"] = agentName
		extra["agent_bound"] = agentBound
	}
	recordTopupLogWithExtra(userId, fmt.Sprintf("通过兑换码充值 %s，兑换码ID %d", logger.LogQuota(redemption.Quota), redemption.Id),
		callerIp, PaymentMethodRedemption, "", extra)
	return redemption.Quota, nil
}

func (redemption *Redemption) Insert() error {
	var err error
	err = DB.Create(redemption).Error
	return err
}

func (redemption *Redemption) SelectUpdate() error {
	// This can update zero values
	return DB.Model(redemption).Select("redeemed_time", "status").Updates(redemption).Error
}

// Update Make sure your token's fields is completed, because this will update non-zero values
func (redemption *Redemption) Update() error {
	var err error
	err = DB.Model(redemption).Select("name", "status", "quota", "redeemed_time", "expired_time").Updates(redemption).Error
	return err
}

func (redemption *Redemption) Delete() error {
	var err error
	err = DB.Delete(redemption).Error
	return err
}

func DeleteRedemptionById(id int) (err error) {
	if id == 0 {
		return errors.New("id 为空！")
	}
	redemption := Redemption{Id: id}
	err = DB.Where(redemption).First(&redemption).Error
	if err != nil {
		return err
	}
	return redemption.Delete()
}

func DeleteInvalidRedemptions() (int64, error) {
	now := common.GetTimestamp()
	result := DB.Where("status IN ? OR (status = ? AND expired_time != 0 AND expired_time < ?)", []int{common.RedemptionCodeStatusUsed, common.RedemptionCodeStatusDisabled}, common.RedemptionCodeStatusEnabled, now).Delete(&Redemption{})
	return result.RowsAffected, result.Error
}
