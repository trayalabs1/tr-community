package account_querier

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/role/role_querier"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/internal/ent"
	account_ent "github.com/Southclaws/storyden/internal/ent/account"
	entpredicate "github.com/Southclaws/storyden/internal/ent/predicate"
	role_ent "github.com/Southclaws/storyden/internal/ent/role"
)

type Querier struct {
	db          *ent.Client
	roleQuerier *role_querier.Querier
}

func New(db *ent.Client, roleQuerier *role_querier.Querier) *Querier {
	return &Querier{db: db, roleQuerier: roleQuerier}
}

func (d *Querier) GetByID(ctx context.Context, id account.AccountID) (*account.AccountWithEdges, error) {
	q := d.db.Account.
		Query().
		Where(account_ent.ID(xid.ID(id))).
		WithTags().
		WithEmails(account.SelectEmailFields).
		WithInvitedBy(func(iq *ent.InvitationQuery) {
			iq.WithCreator(func(aq *ent.AccountQuery) {
				aq.WithAccountRoles(func(arq *ent.AccountRolesQuery) { arq.WithRole() })
			})
		}).
		WithAuthentication()

	result, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}

		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	hr, err := d.roleQuerier.ListFor(ctx, result)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	acc, err := account.MapAccount(hr)(result)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return acc, nil
}

func (d *Querier) GetByIDForSession(ctx context.Context, id account.AccountID) (*account.AccountWithEdges, error) {
	return d.getSlim(ctx, account_ent.ID(xid.ID(id)))
}

func (d *Querier) LookupByHandleSlim(ctx context.Context, handle string) (*account.AccountWithEdges, bool, error) {
	acc, err := d.getSlim(ctx, account_ent.Handle(handle))
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, false, nil
		}

		return nil, false, err
	}

	return acc, true, nil
}

func (d *Querier) getSlim(ctx context.Context, where entpredicate.Account) (*account.AccountWithEdges, error) {
	result, err := d.db.Account.
		Query().
		Where(where).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}

		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	hr, err := d.roleQuerier.ListFor(ctx, result)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	ref, err := account.MapRef(result)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return &account.AccountWithEdges{
		Account: *ref,
		Roles:   hr,
	}, nil
}

func (d *Querier) GetHandleAndMetadata(ctx context.Context, id account.AccountID) (string, map[string]any, error) {
	acc, err := d.db.Account.
		Query().
		Where(account_ent.ID(xid.ID(id))).
		Select(account_ent.FieldHandle, account_ent.FieldMetadata).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return "", nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	return acc.Handle, acc.Metadata, nil
}

func (d *Querier) LookupByHandle(ctx context.Context, handle string) (*account.AccountWithEdges, bool, error) {
	q := d.db.Account.
		Query().
		Where(account_ent.Handle(handle)).
		WithTags().
		WithEmails(account.SelectEmailFields).
		WithInvitedBy(func(iq *ent.InvitationQuery) {
			iq.WithCreator(func(aq *ent.AccountQuery) {
				aq.WithAccountRoles(func(arq *ent.AccountRolesQuery) { arq.WithRole() })
			})
		}).
		WithAuthentication()

	result, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, false, nil
		}

		return nil, false, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	hr, err := d.roleQuerier.ListFor(ctx, result)
	if err != nil {
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}

	acc, err := account.MapAccount(hr)(result)
	if err != nil {
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}

	return acc, true, nil
}

func (d *Querier) ListByHeldPermission(ctx context.Context, perms ...rbac.Permission) ([]*account.Account, error) {
	if len(perms) == 0 {
		return []*account.Account{}, nil
	}

	predicates := make([]entpredicate.Account, 0, len(perms)+1)
	predicates = append(predicates, account_ent.Admin(true))

	for _, perm := range perms {
		p := perm.String()
		predicates = append(predicates, account_ent.HasRolesWith(entpredicate.Role(func(s *sql.Selector) {
			s.Where(sqljson.ValueContains(role_ent.FieldPermissions, p))
		})))
	}

	accounts, err := d.db.Account.Query().
		Where(account_ent.DeletedAtIsNil()).
		Where(account_ent.Or(predicates...)).
		Unique(true).
		Order(account_ent.ByCreatedAt()).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(accounts, account.MapRef)
}

// GetAllHandles fetches all non-temporary handles from database
// Returns only handle strings for memory efficiency during username seeding
func (d *Querier) GetAllHandles(ctx context.Context) ([]string, error) {
	var handles []string

	err := d.db.Account.
		Query().
		Where(
			// Exclude temporary handles
			account_ent.Not(account_ent.HandleHasPrefix("temp_")),
		).
		Select(account_ent.FieldHandle).
		Scan(ctx, &handles)

	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return handles, nil
}

// TempAccount is a minimal projection of an account carrying a temporary handle,
// used by bulk handle regeneration.
type TempAccount struct {
	ID     xid.ID
	Handle string
	Name   string
}

// ListTempAccounts returns up to limit accounts whose handle still carries the
// temporary "temp_" prefix, ordered by ID, starting after the given cursor.
// Passing a zero cursor starts from the beginning. Keyset pagination keeps each
// page cheap regardless of table size.
func (d *Querier) ListTempAccounts(ctx context.Context, after xid.ID, limit int) ([]TempAccount, error) {
	q := d.db.Account.
		Query().
		Where(
			account_ent.HandleHasPrefix("temp_"),
			account_ent.DeletedAtIsNil(),
		)

	if !after.IsNil() {
		q = q.Where(account_ent.IDGT(after))
	}

	var rows []TempAccount
	err := q.
		Order(account_ent.ByID()).
		Limit(limit).
		Select(account_ent.FieldID, account_ent.FieldHandle, account_ent.FieldName).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return rows, nil
}

// ExistingHandles returns the subset of the given candidate handles that are
// already taken by some account. Used to filter generated handles in bulk
// instead of one lookup per candidate.
func (d *Querier) ExistingHandles(ctx context.Context, candidates []string) (map[string]bool, error) {
	taken := make(map[string]bool, len(candidates))
	if len(candidates) == 0 {
		return taken, nil
	}

	var handles []string
	err := d.db.Account.
		Query().
		Where(account_ent.HandleIn(candidates...)).
		Select(account_ent.FieldHandle).
		Scan(ctx, &handles)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, h := range handles {
		taken[h] = true
	}

	return taken, nil
}

// CountNonTempAccounts returns count of accounts with permanent handles
// Used to determine if Redis username cache needs reseeding
func (d *Querier) CountNonTempAccounts(ctx context.Context) (int, error) {
	count, err := d.db.Account.
		Query().
		Where(account_ent.Not(account_ent.HandleHasPrefix("temp_"))).
		Count(ctx)

	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}

	return count, nil
}
