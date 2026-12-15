package cached

import (
	"context"
	"encoding/json"

	"github.com/hung-senbox/senbox-cache-service/pkg/cache"
	keys "github.com/hung-senbox/senbox-cache-service/pkg/cache/keys_cache"
)

type CachedMainGateway interface {
	GetUserCache(ctx context.Context, userID string) (map[string]interface{}, error)
	GetStudentCache(ctx context.Context, studentID string) (map[string]interface{}, error)
	GetTeacherCache(ctx context.Context, teacherID string) (map[string]interface{}, error)
	GetStaffCache(ctx context.Context, staffID string) (map[string]interface{}, error)
	GetParentCache(ctx context.Context, parentID string) (map[string]interface{}, error)
	GetChildCache(ctx context.Context, childID string) (map[string]interface{}, error)
	GetUserCacheMap(ctx context.Context, userIDs []string) (map[string]map[string]interface{}, error)
	GetStudentCacheMap(ctx context.Context, studentIDs []string) (map[string]map[string]interface{}, error)
	GetTeacherCacheMap(ctx context.Context, teacherIDs []string) (map[string]map[string]interface{}, error)
	GetStaffCacheMap(ctx context.Context, staffIDs []string) (map[string]map[string]interface{}, error)
	GetParentCacheMap(ctx context.Context, parentIDs []string) (map[string]map[string]interface{}, error)
	GetChildCacheMap(ctx context.Context, childIDs []string) (map[string]map[string]interface{}, error)
	GetTeacherByUserAndOrgCache(ctx context.Context, userID, orgID string) (map[string]interface{}, error)
	GetStaffByUserAndOrgCache(ctx context.Context, userID, orgID string) (map[string]interface{}, error)
	GetUserByTeacherCache(ctx context.Context, teacherID string) (map[string]interface{}, error)
	GetParentByUserCache(ctx context.Context, userID string) (map[string]interface{}, error)

	// ======================== Image Cache ========================
	GetUserImageCache(ctx context.Context, userID string) (map[string]interface{}, error)
	GetStudentImageCache(ctx context.Context, studentID string) (map[string]interface{}, error)
	GetTeacherImageCache(ctx context.Context, teacherID string) (map[string]interface{}, error)
	GetStaffImageCache(ctx context.Context, staffID string) (map[string]interface{}, error)
	GetParentImageCache(ctx context.Context, parentID string) (map[string]interface{}, error)
	GetChildImageCache(ctx context.Context, childID string) (map[string]interface{}, error)

	// ======================== Image by key Cache ========================
	GetImageByKeyCache(ctx context.Context, key string) (string, error)

	// ======================== By code and org Cache ========================
	GetStudentByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error)
	GetTeacherByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error)
	GetStaffByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error)
	GetParentByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error)
	GetDeviceNickNameAndOrgByCodeCache(ctx context.Context, code, orgID string) (string, error)
}

type cachedMainService struct {
	cache *cache.RedisCache
}

func NewCachedMainGateway(cache *cache.RedisCache) CachedMainGateway {
	return &cachedMainService{
		cache: cache,
	}
}

// ========================
// === GET CACHE ===
// ========================

func (c *cachedMainService) GetUserCache(ctx context.Context, userID string) (map[string]interface{}, error) {
	if userID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.UserCacheKey(userID))
}

func (c *cachedMainService) GetStudentCache(ctx context.Context, studentID string) (map[string]interface{}, error) {
	if studentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StudentCacheKey(studentID))
}

func (c *cachedMainService) GetTeacherCache(ctx context.Context, teacherID string) (map[string]interface{}, error) {
	if teacherID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.TeacherCacheKey(teacherID))
}

func (c *cachedMainService) GetStaffCache(ctx context.Context, staffID string) (map[string]interface{}, error) {
	if staffID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StaffCacheKey(staffID))
}

func (c *cachedMainService) GetParentCache(ctx context.Context, parentID string) (map[string]interface{}, error) {
	if parentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ParentCacheKey(parentID))
}

func (c *cachedMainService) GetChildCache(ctx context.Context, childID string) (map[string]interface{}, error) {
	if childID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ChildCacheKey(childID))
}

func (c *cachedMainService) GetUserCacheMap(ctx context.Context, userIDs []string) (map[string]map[string]interface{}, error) {
	return c.getCacheMap(ctx, userIDs, keys.UserCacheKey)
}

func (c *cachedMainService) GetStudentCacheMap(ctx context.Context, studentIDs []string) (map[string]map[string]interface{}, error) {
	return c.getCacheMap(ctx, studentIDs, keys.StudentCacheKey)
}

func (c *cachedMainService) GetTeacherCacheMap(ctx context.Context, teacherIDs []string) (map[string]map[string]interface{}, error) {
	return c.getCacheMap(ctx, teacherIDs, keys.TeacherCacheKey)
}

func (c *cachedMainService) GetStaffCacheMap(ctx context.Context, staffIDs []string) (map[string]map[string]interface{}, error) {
	return c.getCacheMap(ctx, staffIDs, keys.StaffCacheKey)
}

func (c *cachedMainService) GetParentCacheMap(ctx context.Context, parentIDs []string) (map[string]map[string]interface{}, error) {
	return c.getCacheMap(ctx, parentIDs, keys.ParentCacheKey)
}

func (c *cachedMainService) GetChildCacheMap(ctx context.Context, childIDs []string) (map[string]map[string]interface{}, error) {
	return c.getCacheMap(ctx, childIDs, keys.ChildCacheKey)
}

func (c *cachedMainService) getCacheMap(ctx context.Context, ids []string, cacheKey func(string) string) (map[string]map[string]interface{}, error) {
	cacheKeys := make([]string, 0, len(ids))
	idsByKey := make(map[string]string, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		key := cacheKey(id)
		if _, exists := idsByKey[key]; exists {
			continue
		}
		idsByKey[key] = id
		cacheKeys = append(cacheKeys, key)
	}

	values, err := c.cache.GetStrings(ctx, cacheKeys)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]map[string]interface{}, len(values))
	for key, raw := range values {
		var value map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			return nil, err
		}
		if len(value) != 0 {
			byID[idsByKey[key]] = value
		}
	}
	return byID, nil
}

func (c *cachedMainService) GetTeacherByUserAndOrgCache(ctx context.Context, userID, orgID string) (map[string]interface{}, error) {
	if userID == "" || orgID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.TeacherByUserAndOrgCacheKey(userID, orgID))
}

func (c *cachedMainService) GetStaffByUserAndOrgCache(ctx context.Context, userID, orgID string) (map[string]interface{}, error) {
	if userID == "" || orgID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StaffByUserAndOrgCacheKey(userID, orgID))
}

func (c *cachedMainService) GetUserByTeacherCache(ctx context.Context, teacherID string) (map[string]interface{}, error) {
	if teacherID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.UserByTeacherCacheKey(teacherID))
}

func (c *cachedMainService) GetParentByUserCache(ctx context.Context, userID string) (map[string]interface{}, error) {
	if userID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ParentByUserCacheKey(userID))
}

// ======================== Image Cache ========================
func (c *cachedMainService) GetUserImageCache(ctx context.Context, userID string) (map[string]interface{}, error) {
	if userID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.UserImageCacheKey(userID))
}

func (c *cachedMainService) GetStudentImageCache(ctx context.Context, studentID string) (map[string]interface{}, error) {
	if studentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StudentImageCacheKey(studentID))
}

func (c *cachedMainService) GetTeacherImageCache(ctx context.Context, teacherID string) (map[string]interface{}, error) {
	if teacherID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.TeacherImageCacheKey(teacherID))
}

func (c *cachedMainService) GetStaffImageCache(ctx context.Context, staffID string) (map[string]interface{}, error) {
	if staffID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StaffImageCacheKey(staffID))
}

func (c *cachedMainService) GetParentImageCache(ctx context.Context, parentID string) (map[string]interface{}, error) {
	if parentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ParentImageCacheKey(parentID))
}

func (c *cachedMainService) GetChildImageCache(ctx context.Context, childID string) (map[string]interface{}, error) {
	if childID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ChildImageCacheKey(childID))
}

// ======================== Image by key Cache ========================
func (c *cachedMainService) GetImageByKeyCache(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.ImageByKeyCacheKey(key))
}

// ======================== By code and org Cache ========================
func (c *cachedMainService) GetStudentByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error) {
	if code == "" || orgID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StudentByCodeAndOrgCacheKey(code, orgID))
}

func (c *cachedMainService) GetTeacherByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error) {
	if code == "" || orgID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.TeacherByCodeAndOrgCacheKey(code, orgID))
}

func (c *cachedMainService) GetStaffByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error) {
	if code == "" || orgID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StaffByCodeAndOrgCacheKey(code, orgID))
}

func (c *cachedMainService) GetParentByCodeAndOrgCache(ctx context.Context, code, orgID string) (map[string]interface{}, error) {
	if code == "" || orgID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ParentByCodeAndOrgCacheKey(code, orgID))
}

func (c *cachedMainService) GetDeviceNickNameAndOrgByCodeCache(ctx context.Context, code, orgID string) (string, error) {
	if code == "" || orgID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.DeviceNickNameAndOrgByCodeCacheKey(code, orgID))
}
