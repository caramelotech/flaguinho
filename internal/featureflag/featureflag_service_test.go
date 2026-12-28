package featureflag

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/mongodb/mongodbtest"
	"github.com/caramelotech/flaguinho/internal/strategy"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

func TestFeatureflagService_CreateOrUpdate(t *testing.T) {
	type fields struct {
		repository Adapter
	}

	type args struct {
		featureflag Entity
		behavior    func(featureflag Entity)
	}

	control := gomock.NewController(t)
	repository := NewMockFeatureFlagRepository(control)

	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "should be create new feature flag",
			fields: fields{
				repository: repository,
			},
			args: args{
				behavior: func(ff Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), gomock.Any()).Return(ff, nil)
					repository.EXPECT().SaveFFIfVersion(gomock.Any(), gomock.Any(), gomock.Any(), Version(1)).Return(nil)
				},
				featureflag: Entity{
					ID:         uuid.New(),
					FlagName:   "teste1",
					Strategies: strategy.Strategy{},
					Active:     true,
					CreatedAt:  time.Now(),
					Version:    1,
				},
			},
			wantErr: false,
		},
		{
			name: "should be update feature flag",
			fields: fields{
				repository: repository,
			},
			args: args{
				behavior: func(ff Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), gomock.Any()).Return(Entity{}, errorutils.NewNotFoundError("featureflag"))
					repository.EXPECT().CreateFF(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, _ string, created Entity) error {
						if created.ID == uuid.Nil || created.Version != 1 {
							t.Errorf("CreateFF() got = %+v, want a new id and version 1", created)
						}
						return nil
					})
				},
				featureflag: Entity{
					FlagName: "teste1",
					Strategies: strategy.Strategy{
						WithStrategy: true,
						SessionsID:   map[string]bool{"01J2BNZV8E3866GHMFFHDBZ3CD": true},
					},
					Active:    true,
					CreatedAt: time.Now(),
				},
			},
			wantErr: false,
		},
		{
			name: "should be not create ff, return error get ff",
			fields: fields{
				repository: repository,
			},
			args: args{
				behavior: func(ff Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), gomock.Any()).Return(Entity{}, errors.New("error read file"))
				},
				featureflag: Entity{
					ID:       uuid.New(),
					FlagName: "teste1",
					Strategies: strategy.Strategy{
						WithStrategy: true,
						SessionsID:   map[string]bool{"01J2BNZV8E3866GHMFFHDBZ3CD": true},
					},
					Active:    true,
					CreatedAt: time.Now(),
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := Service{
				repository: tt.fields.repository,
				auditor:    noopAuditor{},
			}
			tt.args.behavior(tt.args.featureflag)
			if _, err := repo.CreateOrUpdate(context.Background(), "proj-a", tt.args.featureflag, false, false); (err != nil) != tt.wantErr {
				t.Errorf("CreateOrUpdate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// racingRepository roda beforeSave uma vez, entre a leitura e a gravação do service.
type racingRepository struct {
	Adapter
	beforeSave func()
}

func (r *racingRepository) SaveFFIfVersion(ctx context.Context, project string, input Entity, expectedVersion Version) error {
	if race := r.beforeSave; race != nil {
		r.beforeSave = nil
		race()
	}
	return r.Adapter.SaveFFIfVersion(ctx, project, input, expectedVersion)
}

func onEveryRepository(t *testing.T, test func(t *testing.T, repository Adapter)) {
	t.Run("jsonfile", func(t *testing.T) { test(t, jsonfileRepo(t)) })
	t.Run("mongodb", func(t *testing.T) {
		repository, err := NewMongoDBFeatureFlagRepository(mongodbtest.NewDatabase(t))
		if err != nil {
			t.Fatal(err)
		}
		test(t, repository)
	})
}

// Cenário 008-37 da spec 008.
func TestFeatureflagService_ForceDoesNotReuseVersion(t *testing.T) {
	onEveryRepository(t, func(t *testing.T, repository Adapter) {
		ctx := context.Background()
		racing := &racingRepository{Adapter: repository}
		service := NewFeatureflagService(racing, noopAuditor{})
		created, err := service.CreateOrUpdate(ctx, "proj-a", Entity{FlagName: "flag", Active: true}, false, false)
		if err != nil {
			t.Fatal(err)
		}

		var edited Entity
		racing.beforeSave = func() {
			if edited, err = service.CreateOrUpdate(ctx, "proj-a", created, false, false); err != nil {
				t.Fatal(err)
			}
		}
		forced, err := service.CreateOrUpdate(ctx, "proj-a", Entity{FlagName: "flag"}, false, true)
		if err != nil {
			t.Fatal(err)
		}
		if edited.Version != 2 || forced.Version != 3 {
			t.Fatalf("versions = %d and %d, want 2 for the edit and 3 for the force", edited.Version, forced.Version)
		}

		var conflict *VersionConflictError
		if _, err := service.CreateOrUpdate(ctx, "proj-a", edited, false, false); !errors.As(err, &conflict) {
			t.Fatalf("edit read before the force = %v, want VersionConflictError", err)
		}
	})
}

func TestFeatureflagService_SaveStopsAfterThreeAttempts(t *testing.T) {
	repository := NewMockFeatureFlagRepository(gomock.NewController(t))
	repository.EXPECT().GetFF(gomock.Any(), "proj-a", "flag").
		Return(Entity{ID: uuid.New(), FlagName: "flag", Version: 1}, nil).Times(3)
	repository.EXPECT().SaveFFIfVersion(gomock.Any(), "proj-a", gomock.Any(), Version(1)).
		Return(ErrVersionMismatch).Times(3)
	service := NewFeatureflagService(repository, noopAuditor{})

	if _, err := service.CreateOrUpdate(context.Background(), "proj-a", Entity{FlagName: "flag"}, false, true); err == nil {
		t.Fatal("CreateOrUpdate() error = nil, want an error after 3 attempts")
	}
}

func TestFeatureflagService_FlagDeletedDuringSave(t *testing.T) {
	onEveryRepository(t, func(t *testing.T, repository Adapter) {
		ctx := context.Background()
		racing := &racingRepository{Adapter: repository}
		service := NewFeatureflagService(racing, noopAuditor{})
		created, err := service.CreateOrUpdate(ctx, "proj-a", Entity{FlagName: "flag"}, false, false)
		if err != nil {
			t.Fatal(err)
		}
		deleteFlag := func() {
			if err := repository.DeleteFF(ctx, "proj-a", "flag"); err != nil {
				t.Fatal(err)
			}
		}

		racing.beforeSave = deleteFlag
		var notFound *errorutils.NotFoundError
		if _, err := service.CreateOrUpdate(ctx, "proj-a", created, false, false); !errors.As(err, &notFound) {
			t.Fatalf("edit of a deleted flag = %v, want NotFoundError", err)
		}

		if _, err := service.CreateOrUpdate(ctx, "proj-a", Entity{FlagName: "flag"}, false, false); err != nil {
			t.Fatal(err)
		}
		racing.beforeSave = deleteFlag
		forced, err := service.CreateOrUpdate(ctx, "proj-a", Entity{FlagName: "flag"}, false, true)
		if err != nil || forced.Version != 1 {
			t.Fatalf("force on a deleted flag = %+v, %v; want it created with version 1", forced, err)
		}
	})
}

func TestFeatureflagService_GetFeatureFlag(t *testing.T) {
	control := gomock.NewController(t)
	repository := NewMockFeatureFlagRepository(control)

	type fields struct {
		repository Adapter
	}
	type args struct {
		key       string
		sessionID string
		behavior  func(key string, sessionID string, featureflag Entity)
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		want    Entity
		wantErr bool
	}{
		{
			name: "should be return ff without strategy active",
			fields: fields{
				repository: repository,
			},
			args: args{
				key:       "teste1",
				sessionID: "",
				behavior: func(key string, sessionID string, featureflag Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), key).Return(featureflag, nil)
				},
			},
			want: Entity{
				ID:         uuid.New(),
				FlagName:   "teste1",
				Strategies: strategy.Strategy{},
				Active:     true,
				CreatedAt:  time.Now(),
			},
			wantErr: false,
		},
		{
			name: "should be return ff with sticky percent strategy",
			fields: fields{
				repository: repository,
			},
			args: args{
				key:       "teste2",
				sessionID: "",
				behavior: func(key string, sessionID string, featureflag Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), key).Return(featureflag, nil)
				},
			},
			want: Entity{
				ID:       uuid.New(),
				FlagName: "teste2",
				Strategies: strategy.Strategy{
					WithStrategy: true,
					Percent:      50,
				},
				// sticky hash(teste2:) % 100 = 12 < 50 → active
				Active:    true,
				CreatedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "should be return ff with session whitelist strategy",
			fields: fields{
				repository: repository,
			},
			args: args{
				key:       "teste2",
				sessionID: "01J2BQ9Y19SHS6F6PMZQCH9Z70",
				behavior: func(key string, sessionID string, featureflag Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), key).Return(featureflag, nil)
				},
			},
			want: Entity{
				ID:       uuid.New(),
				FlagName: "teste2",
				Strategies: strategy.Strategy{
					WithStrategy: true,
					SessionsID:   map[string]bool{"01J2BQ9Y19SHS6F6PMZQCH9Z70": true},
				},
				Active:    true,
				CreatedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "should be return error retrieve ff",
			fields: fields{
				repository: repository,
			},
			args: args{
				key:       "teste2",
				sessionID: "01J2BQ9Y19SHS6F6PMZQCH9Z70",
				behavior: func(key string, sessionID string, featureflag Entity) {
					repository.EXPECT().GetFF(gomock.Any(), gomock.Any(), key).Return(featureflag, errors.New("os read file error"))
				},
			},
			want:    Entity{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ff := Service{
				repository: tt.fields.repository,
				auditor:    noopAuditor{},
			}

			tt.args.behavior(tt.args.key, tt.args.sessionID, tt.want)

			got, err := ff.GetFeatureFlag(context.Background(), "proj-a", tt.args.key, tt.args.sessionID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetFeatureFlag() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetFeatureFlag() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFeatureflagService_InactiveOverridesStrategy(t *testing.T) {
	strategies := map[string]strategy.Strategy{
		"percent": {WithStrategy: true, Percent: 100},
		"session": {WithStrategy: true, SessionsID: map[string]bool{"user-1": true}},
	}

	for name, s := range strategies {
		t.Run(name, func(t *testing.T) {
			repository := NewMockFeatureFlagRepository(gomock.NewController(t))
			repository.EXPECT().GetFF(gomock.Any(), "proj-a", "flag").
				Return(Entity{FlagName: "flag", Strategies: s}, nil).Times(2)
			service := Service{repository: repository, auditor: noopAuditor{}}

			entity, err := service.GetFeatureFlag(context.Background(), "proj-a", "flag", "user-1")
			if entity.Active || err != nil {
				t.Errorf("GetFeatureFlag() = %v, %v; want false, nil", entity.Active, err)
			}

			flag, err := service.GetFeatureFlagBySDK(context.Background(), "proj-a", "flag", "user-1")
			if flag.Active || err != nil {
				t.Errorf("GetFeatureFlagBySDK() = %v, %v; want false, nil", flag.Active, err)
			}
		})
	}
}
