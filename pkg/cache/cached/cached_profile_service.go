package cached

import (
	"context"
	"sort"

	"github.com/hung-senbox/senbox-cache-service/pkg/cache"
	keys "github.com/hung-senbox/senbox-cache-service/pkg/cache/keys_cache"
	"github.com/hung-senbox/senbox-cache-service/pkg/model/profile"
)

type CachedProfileGateway interface {
	GetUserCode(ctx context.Context, userID string) (string, error)
	GetStudentCode(ctx context.Context, studentID string) (string, error)
	GetTeacherCode(ctx context.Context, teacherID string) (string, error)
	GetStaffCode(ctx context.Context, staffID string) (string, error)
	GetParentCode(ctx context.Context, parentID string) (string, error)
	GetChildCode(ctx context.Context, childID string) (string, error)
	GetDeviceCode(ctx context.Context, deviceID string) (string, error)
	GetOrganizationCode(ctx context.Context, organizationID string) (string, error)
	GetChildEnrollment(ctx context.Context, childID string) (map[string]interface{}, error)

	// Code map methods return non-empty cached codes keyed by ID.
	GetUserCodeMap(ctx context.Context, userIds []string) (map[string]string, error)
	GetStudentCodeMap(ctx context.Context, studentIds []string) (map[string]string, error)
	GetTeacherCodeMap(ctx context.Context, teacherIds []string) (map[string]string, error)
	GetStaffCodeMap(ctx context.Context, staffIds []string) (map[string]string, error)
	GetParentCodeMap(ctx context.Context, parentIds []string) (map[string]string, error)
	GetChildCodeMap(ctx context.Context, childIds []string) (map[string]string, error)
	GetDeviceCodeMap(ctx context.Context, deviceIds []string) (map[string]string, error)
	GetOrganizationCodeMap(ctx context.Context, organizationIds []string) (map[string]string, error)

	// language setting cache key
	GetStudentLanguageSetting(ctx context.Context, studentID string) (map[string]interface{}, error)
	GetTeacherLanguageSetting(ctx context.Context, teacherID string) (map[string]interface{}, error)
	GetStaffLanguageSetting(ctx context.Context, staffID string) (map[string]interface{}, error)
	GetParentLanguageSetting(ctx context.Context, parentID string) (map[string]interface{}, error)
	GetChildLanguageSetting(ctx context.Context, childID string) (map[string]interface{}, error)

	// Language setting maps contain only cached values keyed by ID.
	GetStudentLanguageSettingMap(ctx context.Context, studentIDs []string) (map[string]map[string]interface{}, error)
	GetTeacherLanguageSettingMap(ctx context.Context, teacherIDs []string) (map[string]map[string]interface{}, error)
	GetStaffLanguageSettingMap(ctx context.Context, staffIDs []string) (map[string]map[string]interface{}, error)
	GetParentLanguageSettingMap(ctx context.Context, parentIDs []string) (map[string]map[string]interface{}, error)
	GetChildLanguageSettingMap(ctx context.Context, childIDs []string) (map[string]map[string]interface{}, error)

	// Get blocked user cache key
	GetBlockedUserCacheKey(ctx context.Context, userID string) (map[string]interface{}, error)
	GetBlockedStudentCacheKey(ctx context.Context, studentID string) (map[string]interface{}, error)
	GetBlockedTeacherCacheKey(ctx context.Context, teacherID string) (map[string]interface{}, error)
	GetBlockedStaffCacheKey(ctx context.Context, staffID string) (map[string]interface{}, error)
	GetBlockedParentCacheKey(ctx context.Context, parentID string) (map[string]interface{}, error)
	GetBlockedChildCacheKey(ctx context.Context, childID string) (map[string]interface{}, error)

	// Blocked cache maps contain only cached values keyed by ID.
	GetBlockedUserCacheMap(ctx context.Context, userIDs []string) (map[string]map[string]interface{}, error)
	GetBlockedStudentCacheMap(ctx context.Context, studentIDs []string) (map[string]map[string]interface{}, error)
	GetBlockedTeacherCacheMap(ctx context.Context, teacherIDs []string) (map[string]map[string]interface{}, error)
	GetBlockedStaffCacheMap(ctx context.Context, staffIDs []string) (map[string]map[string]interface{}, error)
	GetBlockedParentCacheMap(ctx context.Context, parentIDs []string) (map[string]map[string]interface{}, error)
	GetBlockedChildCacheMap(ctx context.Context, childIDs []string) (map[string]map[string]interface{}, error)

	// Get parent report languages
	GetParentReportLanguages(ctx context.Context, parentID string) ([]map[string]interface{}, error)
	GetParentReportLanguagesMap(ctx context.Context, parentIDs []string) (map[string][]map[string]interface{}, error)

	// Get user service permission
	GetUserServicePermission(ctx context.Context, userID string) ([]map[string]interface{}, error)
	GetOrganizationServicePermission(ctx context.Context, organizationID string) ([]map[string]interface{}, error)
	GetAllServices(ctx context.Context) ([]map[string]interface{}, error)
	GetAllPermissions(ctx context.Context) ([]map[string]interface{}, error)

	// Get student information
	GetStudentInformationsByOrgId(ctx context.Context, orgID string) ([]*profile.StudentInformation, error)

	// Get family
	GetFamily(ctx context.Context, familyID string) (*profile.Family, error)
}

type cachedProfileService struct {
	cache *cache.RedisCache
}

func NewCachedProfileGateway(cache *cache.RedisCache) CachedProfileGateway {
	return &cachedProfileService{
		cache: cache,
	}
}

func (c *cachedProfileService) GetFamily(ctx context.Context, familyID string) (*profile.Family, error) {
	if familyID == "" {
		return nil, nil
	}

	var family *profile.Family
	if err := c.cache.Get(ctx, keys.FamilyCacheKey(familyID), &family); err != nil {
		return nil, err
	}

	return family, nil
}

// GetStudentInformationsByOrgId returns cached students for an organization,
// ordered by cache key. Concurrent cache changes are not an atomic snapshot.
func (c *cachedProfileService) GetStudentInformationsByOrgId(ctx context.Context, orgID string) ([]*profile.StudentInformation, error) {
	if orgID == "" {
		return nil, nil
	}

	matches, err := c.scanStudentInformationsByOrgId(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return studentInformationsSortedByCacheKey(matches), nil
}

func (c *cachedProfileService) scanStudentInformationsByOrgId(ctx context.Context, orgID string) (map[string]*profile.StudentInformation, error) {
	seen := make(map[string]struct{})
	matches := make(map[string]*profile.StudentInformation)
	var cursor uint64
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		page, next, err := c.cache.Scan(ctx, cursor, keys.StudentInformationCacheKey("*"), 100)
		if err != nil {
			return nil, err
		}
		if err := c.collectStudentInformationsFromPage(ctx, orgID, page, seen, matches); err != nil {
			return nil, err
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return matches, nil
}

func (c *cachedProfileService) collectStudentInformationsFromPage(
	ctx context.Context,
	orgID string,
	page []string,
	seen map[string]struct{},
	matches map[string]*profile.StudentInformation,
) error {
	for _, key := range page {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		var student *profile.StudentInformation
		if err := c.cache.Get(ctx, key, &student); err != nil {
			return err
		}
		if student != nil && student.OrganizationId == orgID {
			matches[key] = student
		}
	}
	return nil
}

func studentInformationsSortedByCacheKey(matches map[string]*profile.StudentInformation) []*profile.StudentInformation {
	matchingKeys := make([]string, 0, len(matches))
	for key := range matches {
		matchingKeys = append(matchingKeys, key)
	}
	sort.Strings(matchingKeys)
	var result []*profile.StudentInformation
	for _, key := range matchingKeys {
		result = append(result, matches[key])
	}
	return result
}

// ========================
// === GET CODE CACHE ===
// ========================

func (c *cachedProfileService) GetUserCode(ctx context.Context, userID string) (string, error) {
	if userID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.UserCodeCacheKey(userID))
}

func (c *cachedProfileService) GetStudentCode(ctx context.Context, studentID string) (string, error) {
	if studentID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.StudentCodeCacheKey(studentID))
}

func (c *cachedProfileService) GetTeacherCode(ctx context.Context, teacherID string) (string, error) {
	if teacherID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.TeacherCodeCacheKey(teacherID))
}

func (c *cachedProfileService) GetStaffCode(ctx context.Context, staffID string) (string, error) {
	if staffID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.StaffCodeCacheKey(staffID))
}

func (c *cachedProfileService) GetParentCode(ctx context.Context, parentID string) (string, error) {
	if parentID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.ParentCodeCacheKey(parentID))
}

func (c *cachedProfileService) GetChildCode(ctx context.Context, childID string) (string, error) {
	if childID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.ChildCodeCacheKey(childID))
}

func (c *cachedProfileService) GetDeviceCode(ctx context.Context, deviceID string) (string, error) {
	if deviceID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.DeviceCodeCacheKey(deviceID))
}

func (c *cachedProfileService) GetOrganizationCode(ctx context.Context, organizationID string) (string, error) {
	if organizationID == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.OrganizationCodeCacheKey(organizationID))
}

func (c *cachedProfileService) GetUserCodeMap(ctx context.Context, userIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, userIDs, c.GetUserCode)
}

func (c *cachedProfileService) GetStudentCodeMap(ctx context.Context, studentIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, studentIDs, c.GetStudentCode)
}

func (c *cachedProfileService) GetTeacherCodeMap(ctx context.Context, teacherIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, teacherIDs, c.GetTeacherCode)
}

func (c *cachedProfileService) GetStaffCodeMap(ctx context.Context, staffIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, staffIDs, c.GetStaffCode)
}

func (c *cachedProfileService) GetParentCodeMap(ctx context.Context, parentIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, parentIDs, c.GetParentCode)
}

func (c *cachedProfileService) GetChildCodeMap(ctx context.Context, childIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, childIDs, c.GetChildCode)
}

func (c *cachedProfileService) GetDeviceCodeMap(ctx context.Context, deviceIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, deviceIDs, c.GetDeviceCode)
}

func (c *cachedProfileService) GetOrganizationCodeMap(ctx context.Context, organizationIDs []string) (map[string]string, error) {
	return getProfileCodeMap(ctx, organizationIDs, c.GetOrganizationCode)
}

func getProfileCodeMap(ctx context.Context, ids []string, getCode func(context.Context, string) (string, error)) (map[string]string, error) {
	codes := make(map[string]string)
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, found := codes[id]; found {
			continue
		}
		code, err := getCode(ctx, id)
		if err != nil {
			return nil, err
		}
		if code != "" {
			codes[id] = code
		}
	}
	return codes, nil
}

func (c *cachedProfileService) GetChildEnrollment(ctx context.Context, childID string) (map[string]interface{}, error) {
	if childID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ChildEnrollmentCodeCacheKey(childID))
}

// ========================
// === GET LANGUAGE SETTING CACHE ===
// ========================

func (c *cachedProfileService) GetStudentLanguageSetting(ctx context.Context, studentID string) (map[string]interface{}, error) {
	if studentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StudentLanguageSettingCacheKey(studentID))
}

func (c *cachedProfileService) GetTeacherLanguageSetting(ctx context.Context, teacherID string) (map[string]interface{}, error) {
	if teacherID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.TeacherLanguageSettingCacheKey(teacherID))
}

func (c *cachedProfileService) GetStaffLanguageSetting(ctx context.Context, staffID string) (map[string]interface{}, error) {
	if staffID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.StaffLanguageSettingCacheKey(staffID))
}

func (c *cachedProfileService) GetParentLanguageSetting(ctx context.Context, parentID string) (map[string]interface{}, error) {
	if parentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ParentLanguageSettingCacheKey(parentID))
}

func (c *cachedProfileService) GetChildLanguageSetting(ctx context.Context, childID string) (map[string]interface{}, error) {
	if childID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.ChildLanguageSettingCacheKey(childID))
}

func (c *cachedProfileService) GetStudentLanguageSettingMap(ctx context.Context, studentIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, studentIDs, c.GetStudentLanguageSetting)
}

func (c *cachedProfileService) GetTeacherLanguageSettingMap(ctx context.Context, teacherIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, teacherIDs, c.GetTeacherLanguageSetting)
}

func (c *cachedProfileService) GetStaffLanguageSettingMap(ctx context.Context, staffIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, staffIDs, c.GetStaffLanguageSetting)
}

func (c *cachedProfileService) GetParentLanguageSettingMap(ctx context.Context, parentIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, parentIDs, c.GetParentLanguageSetting)
}

func (c *cachedProfileService) GetChildLanguageSettingMap(ctx context.Context, childIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, childIDs, c.GetChildLanguageSetting)
}

// ========================
// === GET BLOCKED USER CACHE KEY ===
// ========================

func (c *cachedProfileService) GetBlockedUserCacheKey(ctx context.Context, userID string) (map[string]interface{}, error) {
	if userID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.BlockedUserCacheKey(userID))
}

func (c *cachedProfileService) GetBlockedStudentCacheKey(ctx context.Context, studentID string) (map[string]interface{}, error) {
	if studentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.BlockedStudentCacheKey(studentID))
}

func (c *cachedProfileService) GetBlockedTeacherCacheKey(ctx context.Context, teacherID string) (map[string]interface{}, error) {
	if teacherID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.BlockedTeacherCacheKey(teacherID))
}

func (c *cachedProfileService) GetBlockedStaffCacheKey(ctx context.Context, staffID string) (map[string]interface{}, error) {
	if staffID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.BlockedStaffCacheKey(staffID))
}

func (c *cachedProfileService) GetBlockedParentCacheKey(ctx context.Context, parentID string) (map[string]interface{}, error) {
	if parentID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.BlockedParentCacheKey(parentID))
}

func (c *cachedProfileService) GetBlockedChildCacheKey(ctx context.Context, childID string) (map[string]interface{}, error) {
	if childID == "" {
		return nil, nil
	}
	return getCache(c.cache, ctx, keys.BlockedChildCacheKey(childID))
}

func (c *cachedProfileService) GetBlockedUserCacheMap(ctx context.Context, userIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, userIDs, c.GetBlockedUserCacheKey)
}

func (c *cachedProfileService) GetBlockedStudentCacheMap(ctx context.Context, studentIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, studentIDs, c.GetBlockedStudentCacheKey)
}

func (c *cachedProfileService) GetBlockedTeacherCacheMap(ctx context.Context, teacherIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, teacherIDs, c.GetBlockedTeacherCacheKey)
}

func (c *cachedProfileService) GetBlockedStaffCacheMap(ctx context.Context, staffIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, staffIDs, c.GetBlockedStaffCacheKey)
}

func (c *cachedProfileService) GetBlockedParentCacheMap(ctx context.Context, parentIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, parentIDs, c.GetBlockedParentCacheKey)
}

func (c *cachedProfileService) GetBlockedChildCacheMap(ctx context.Context, childIDs []string) (map[string]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, childIDs, c.GetBlockedChildCacheKey)
}

func getProfileCacheMap[T map[string]interface{} | []map[string]interface{}](
	ctx context.Context,
	ids []string,
	getCached func(context.Context, string) (T, error),
) (map[string]T, error) {
	valuesByID := make(map[string]T)
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, found := seen[id]; found {
			continue
		}
		seen[id] = struct{}{}

		value, err := getCached(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(value) > 0 {
			valuesByID[id] = value
		}
	}
	return valuesByID, nil
}

// ========================
// === GET PARENT REPORT LANGUAGES ===
// ========================
func (c *cachedProfileService) GetParentReportLanguages(ctx context.Context, parentID string) ([]map[string]interface{}, error) {
	if parentID == "" {
		return nil, nil
	}
	return getCache4ParentReportLanguages(c.cache, ctx, keys.ParentReportLanguagesCacheKey(parentID))
}

// GetParentReportLanguagesMap returns non-empty cached report languages keyed by parent ID.
func (c *cachedProfileService) GetParentReportLanguagesMap(ctx context.Context, parentIDs []string) (map[string][]map[string]interface{}, error) {
	return getProfileCacheMap(ctx, parentIDs, c.GetParentReportLanguages)
}

// ========================
// === GET USER SERVICE PERMISSION ===
// ========================
func (c *cachedProfileService) GetUserServicePermission(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	if userID == "" {
		return nil, nil
	}
	return getCacheArray(c.cache, ctx, keys.UserServicePermissionCacheKey(userID))
}

func (c *cachedProfileService) GetOrganizationServicePermission(ctx context.Context, organizationID string) ([]map[string]interface{}, error) {
	if organizationID == "" {
		return nil, nil
	}
	return getCacheArray(c.cache, ctx, keys.OrganizationServicePermissionCacheKey(organizationID))
}

func (c *cachedProfileService) GetAllServices(ctx context.Context) ([]map[string]interface{}, error) {
	return getCacheArray(c.cache, ctx, keys.AllServicesCacheKey())
}

func (c *cachedProfileService) GetAllPermissions(ctx context.Context) ([]map[string]interface{}, error) {
	return getCacheArray(c.cache, ctx, keys.AllPermissionsCacheKey())
}
