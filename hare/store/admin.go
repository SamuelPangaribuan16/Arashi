package store

import "context"

// ListUsers returns all accounts ordered by username, without their
// password hashes.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, username, role, must_change, created_at
		FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role,
			&u.MustChange, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// SetPassword replaces a password and ends every session of the
// account. mustChange marks the password as temporary.
func (s *Store) SetPassword(
	ctx context.Context, id int, hash string, mustChange bool,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE users SET password_hash = $2, must_change = $3
		WHERE id = $1`, id, hash, mustChange)
	if err := oneUser(res, err); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteUser removes an account; its sessions go with it.
func (s *Store) DeleteUser(ctx context.Context, id int) error {
	return oneUser(s.db.ExecContext(ctx,
		`DELETE FROM users WHERE id = $1`, id))
}

// SetRole makes an account a user or an admin.
func (s *Store) SetRole(
	ctx context.Context, username, role string,
) error {
	return oneUser(s.db.ExecContext(ctx,
		`UPDATE users SET role = $2 WHERE username = $1`,
		username, role))
}
