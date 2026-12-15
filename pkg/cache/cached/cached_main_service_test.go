package cached

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/hung-senbox/senbox-cache-service/pkg/cache"
	keys "github.com/hung-senbox/senbox-cache-service/pkg/cache/keys_cache"
	goredis "github.com/redis/go-redis/v9"
)

type mainCachePipelineHook func(context.Context, []goredis.Cmder) error

func (h mainCachePipelineHook) DialHook(next goredis.DialHook) goredis.DialHook {
	return next
}

func (h mainCachePipelineHook) ProcessHook(next goredis.ProcessHook) goredis.ProcessHook {
	return next
}

func (h mainCachePipelineHook) ProcessPipelineHook(goredis.ProcessPipelineHook) goredis.ProcessPipelineHook {
	return goredis.ProcessPipelineHook(h)
}

func TestMainCacheMapPipeline(t *testing.T) {
	for _, tt := range []struct {
		name string
		key  func(string) string
		get  func(CachedMainGateway, context.Context, []string) (map[string]map[string]interface{}, error)
	}{
		{"user", keys.UserCacheKey, CachedMainGateway.GetUserCacheMap},
		{"student", keys.StudentCacheKey, CachedMainGateway.GetStudentCacheMap},
		{"teacher", keys.TeacherCacheKey, CachedMainGateway.GetTeacherCacheMap},
		{"staff", keys.StaffCacheKey, CachedMainGateway.GetStaffCacheMap},
		{"parent", keys.ParentCacheKey, CachedMainGateway.GetParentCacheMap},
		{"child", keys.ChildCacheKey, CachedMainGateway.GetChildCacheMap},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := goredis.NewClient(&goredis.Options{Addr: "unused:6379"})
			t.Cleanup(func() { _ = client.Close() })
			calls := 0
			client.AddHook(mainCachePipelineHook(func(_ context.Context, cmds []goredis.Cmder) error {
				calls++
				ids := []string{"missing", "hit", "empty", "null"}
				if len(cmds) != len(ids) {
					t.Fatalf("pipeline has %d commands, want %d", len(cmds), len(ids))
				}
				for i, cmd := range cmds {
					if !reflect.DeepEqual(cmd.Args(), []interface{}{"get", tt.key(ids[i])}) {
						t.Fatalf("unexpected pipeline command %v", cmd.Args())
					}
				}
				cmds[0].SetErr(goredis.Nil)
				cmds[1].(*goredis.StringCmd).SetVal(`{"name":"owner"}`)
				cmds[2].(*goredis.StringCmd).SetVal("{}")
				cmds[3].(*goredis.StringCmd).SetVal("null")
				return goredis.Nil
			}))

			gateway := NewCachedMainGateway(cache.NewRedisCache(client))
			ctx := context.Background()
			got, err := tt.get(gateway, ctx, []string{"", "missing", "hit", "hit", "empty", "null"})
			want := map[string]map[string]interface{}{"hit": {"name": "owner"}}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, %v, want %v", got, err, want)
			}
			empty, err := tt.get(gateway, ctx, []string{""})
			if err != nil || len(empty) != 0 || calls != 1 {
				t.Fatalf("empty input got %v, %v with %d pipeline calls", empty, err, calls)
			}
		})
	}
}

func TestMainCacheMapPipelineErrors(t *testing.T) {
	redisErr := errors.New("redis GET failed")
	for _, scenario := range []string{"redis error after miss", "cache unavailable", "invalid JSON"} {
		t.Run(scenario, func(t *testing.T) {
			client := goredis.NewClient(&goredis.Options{Addr: "unused:6379"})
			t.Cleanup(func() { _ = client.Close() })
			client.AddHook(mainCachePipelineHook(func(_ context.Context, cmds []goredis.Cmder) error {
				if scenario == "cache unavailable" {
					return redisErr
				}
				cmds[0].SetErr(goredis.Nil)
				if scenario == "redis error after miss" {
					cmds[1].SetErr(redisErr)
				} else {
					cmds[1].(*goredis.StringCmd).SetVal("{")
				}
				return goredis.Nil
			}))
			gateway := NewCachedMainGateway(cache.NewRedisCache(client))
			result, err := gateway.GetTeacherCacheMap(context.Background(), []string{"missing", "broken"})
			if result != nil || err == nil {
				t.Fatalf("got %v, %v, want nil and an error", result, err)
			}
			if scenario != "invalid JSON" && !errors.Is(err, redisErr) {
				t.Fatalf("got %v, want %v", err, redisErr)
			}
		})
	}
}
