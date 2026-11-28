package dbhealer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
)

func fixSchema(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
 CREATE INDEX IF NOT EXISTS index_PlaylistEntity_listId_nextEntityId ON PlaylistEntity(listId,nextEntityId);
 CREATE INDEX IF NOT EXISTS index_PlaylistEntity_trackId ON PlaylistEntity(trackId);
 DROP TRIGGER IF EXISTS trigger_before_delete_PlaylistEntity;
 CREATE TRIGGER trigger_before_delete_PlaylistEntity BEFORE DELETE ON PlaylistEntity BEGIN
 UPDATE PlaylistEntity SET nextEntityId=CASE WHEN OLD.nextEntityId=OLD.id THEN 0 ELSE OLD.nextEntityId END
 WHERE nextEntityId=OLD.id AND listId IS OLD.listId AND id<>OLD.id; END;
 DROP TRIGGER IF EXISTS trigger_PerformanceData_after_update_Track_timestamp;
 CREATE TRIGGER trigger_PerformanceData_after_update_Track_timestamp
 AFTER UPDATE OF trackData,overviewWaveFormData,beatData,quickCues,loops,activeOnLoadLoops ON PerformanceData
 BEGIN UPDATE Track SET lastEditTime=strftime('%s') WHERE id=NEW.trackId; END;`)
	return err
}

type link struct {
	id, group, next      int64
	title                string
	parentNull, nextNull bool
}

// order preserves each surviving chain, visits heads by ID, then breaks remaining
// cycles at their smallest ID. Each row appears exactly once, including orphans.
func order(nodes []link) []link {
	byID := make(map[int64]link, len(nodes))
	incoming := make(map[int64]bool, len(nodes))
	for _, n := range nodes {
		byID[n.id] = n
	}
	for _, n := range nodes {
		if _, ok := byID[n.next]; ok {
			incoming[n.next] = true
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].id < nodes[j].id })
	out := make([]link, 0, len(nodes))
	seen := make(map[int64]bool, len(nodes))
	walk := func(id int64) {
		for !seen[id] {
			n, ok := byID[id]
			if !ok {
				break
			}
			seen[id] = true
			out = append(out, n)
			id = n.next
		}
	}
	for _, n := range nodes {
		if !incoming[n.id] {
			walk(n.id)
		}
	}
	for _, n := range nodes {
		walk(n.id)
	}
	return out
}

func HealPlaylistEntities(db *sql.DB) error {
	ctx := context.Background()
	return transactionContext(ctx, db, func(tx *sql.Tx) error {
		if err := fixSchema(ctx, tx); err != nil {
			return err
		}
		_, err := healChains(ctx, tx, false)
		return err
	})
}
func HealPlaylistTree(db *sql.DB) error {
	ctx := context.Background()
	return transactionContext(ctx, db, func(tx *sql.Tx) error {
		_, err := healChains(ctx, tx, true)
		if err != nil {
			return err
		}
		return materialize(ctx, tx)
	})
}

func healChains(ctx context.Context, tx *sql.Tx, tree bool) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	table, groupCol, nextCol := "PlaylistEntity", "listId", "nextEntityId"
	if tree {
		table, groupCol, nextCol = "Playlist", "parentListId", "nextListId"
	}
	query := fmt.Sprintf("SELECT id, COALESCE(%s,0), COALESCE(%s,0)", groupCol, nextCol)
	query += ", " + nextCol + " IS NULL"
	if tree {
		query += ", COALESCE(title,''), parentListId IS NULL"
	}
	query += " FROM " + table + " ORDER BY id"
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return 0, err
	}
	var all []link
	for rows.Next() {
		var n link
		var e error
		if tree {
			e = rows.Scan(&n.id, &n.group, &n.next, &n.nextNull, &n.title, &n.parentNull)
		} else {
			e = rows.Scan(&n.id, &n.group, &n.next, &n.nextNull)
		}
		if e != nil {
			rows.Close()
			return 0, e
		}
		all = append(all, n)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	// Break parent cycles and dangling parents too, before building paths. A
	// temporary NULL next value avoids UNIQUE(parentListId,nextListId) collisions.
	changedParents := make(map[int64]bool)
	if tree {
		parents := map[int64]int64{}
		for _, n := range all {
			parents[n.id] = n.group
		}
		done := map[int64]bool{}
		for _, n := range all {
			path := map[int64]bool{}
			id := n.id
			for id != 0 && !done[id] {
				if path[id] {
					parents[id] = 0
					changedParents[id] = true
					break
				}
				path[id] = true
				p, ok := parents[id]
				if !ok {
					break
				}
				if p != 0 {
					if _, ok = parents[p]; !ok {
						parents[id] = 0
						changedParents[id] = true
						break
					}
				}
				id = p
			}
			for id := range path {
				done[id] = true
			}
		}
		for i := range all {
			all[i].group = parents[all[i].id]
		}
	}
	groups := map[int64][]link{}
	for _, n := range all {
		groups[n.group] = append(groups[n.group], n)
	}
	var changes []link
	keys := make([]int64, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		seq := order(groups[k])
		for i, n := range seq {
			next := int64(0)
			if i+1 < len(seq) {
				next = seq[i+1].id
			}
			if next != n.next || n.nextNull || changedParents[n.id] {
				n.next = next
				changes = append(changes, n)
			}
		}
	}
	if len(changes) == 0 {
		return 0, nil
	}
	if tree {
		// Clear every sibling pointer before assigning new parents or links. NULL is
		// temporary and stays invisible outside this transaction.
		if _, err = tx.ExecContext(ctx, "UPDATE Playlist SET nextListId=NULL"); err != nil {
			return 0, err
		}
		// The stock parent-persistence trigger traverses the entire recursive
		// ancestry view. Suspend it while parent cycles are being broken.
		var parentTrigger string
		if len(changedParents) > 0 {
			err = tx.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='trigger' AND name='trigger_after_update_isPersistParent'").Scan(&parentTrigger)
			if err != nil && err != sql.ErrNoRows {
				return 0, err
			}
			if _, err = tx.ExecContext(ctx, "DROP TRIGGER IF EXISTS trigger_after_update_isPersistParent"); err != nil {
				return 0, err
			}
		}
		for _, n := range all {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			if changedParents[n.id] {
				title := n.title
				// Preserve every node when an orphan's title collides at the root.
				for suffix := 0; ; suffix++ {
					var count int
					if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM Playlist WHERE parentListId=0 AND title=? AND id<>?", title, n.id).Scan(&count); err != nil {
						return 0, err
					}
					if count == 0 {
						break
					}
					title = fmt.Sprintf("%s [recovered %d-%d]", n.title, n.id, suffix)
				}
				if _, err = tx.ExecContext(ctx, "UPDATE Playlist SET parentListId=0,title=? WHERE id=?", title, n.id); err != nil {
					return 0, err
				}
			}
		}
		if parentTrigger != "" {
			if _, err = tx.ExecContext(ctx, parentTrigger); err != nil {
				return 0, err
			}
		}
		for _, k := range keys {
			seq := order(groups[k])
			for i, n := range seq {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
				next := int64(0)
				if i+1 < len(seq) {
					next = seq[i+1].id
				}
				if _, err = tx.ExecContext(ctx, "UPDATE Playlist SET nextListId=? WHERE id=?", next, n.id); err != nil {
					return 0, err
				}
			}
		}
	} else {
		for _, n := range changes {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			if _, err = tx.ExecContext(ctx, "UPDATE PlaylistEntity SET nextEntityId=? WHERE id=?", n.next, n.id); err != nil {
				return 0, err
			}
		}
	}
	return len(changes), nil
}

func materialize(ctx context.Context, tx *sql.Tx) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Preserve the stock view as a correctness fallback while edits have dirtied
	// the cache. Existing Engine queries transparently use the fast snapshot.
	var originalCount int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='view' AND name='GuardianOriginalPlaylistPath'").Scan(&originalCount); err != nil {
		return err
	}
	if originalCount == 0 {
		var ddl string
		if err := tx.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='view' AND name='PlaylistPath'").Scan(&ddl); err != nil {
			return err
		}
		upper := strings.ToUpper(ddl)
		nameIdx := strings.Index(upper, "PLAYLISTPATH")
		as := -1
		if nameIdx >= 0 {
			rest := upper[nameIdx+len("PLAYLISTPATH"):]
			if rel := strings.Index(rest, "AS"); rel >= 0 {
				as = nameIdx + len("PLAYLISTPATH") + rel
			}
		}
		if as < 0 {
			return fmt.Errorf("unsupported PlaylistPath definition")
		}
		if _, err := tx.ExecContext(ctx, "CREATE VIEW GuardianOriginalPlaylistPath AS "+ddl[as+2:]); err != nil {
			return err
		}
	}
	// Dirty tracking is O(1) for Engine's own edits; refresh at the next guardian
	// pass. Reads retain a consistent snapshot between refreshes.
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS GuardianCacheState(id INTEGER PRIMARY KEY CHECK(id=1),dirty INTEGER NOT NULL);
 INSERT OR IGNORE INTO GuardianCacheState VALUES(1,1);
 CREATE TABLE IF NOT EXISTS MaterializedPlaylistPath(id INTEGER PRIMARY KEY,parentListId INTEGER,nextListId INTEGER,position INTEGER,path TEXT);
 CREATE INDEX IF NOT EXISTS index_MaterializedPlaylistPath_parent_position ON MaterializedPlaylistPath(parentListId,position);`); err != nil {
		return err
	}
	// Preserve the vendor depth-descending, chain-tail-first position order.
	// Build paths once instead of running an ancestry subquery for every row.
	var liveDDL string
	err := tx.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='view' AND name='GuardianLivePlaylistPath'").Scan(&liveDDL)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	// NULL-terminated chains have no vendor OrderedList row: their distance
	// stays NULL. Equal ranks follow the captured parent/next covering index.
	if !strings.Contains(liveDDL, "p.depth DESC,r.distance,r.parentListId,r.nextListId,p.id") {
		if _, err = tx.ExecContext(ctx, `DROP VIEW IF EXISTS GuardianLivePlaylistPath;
 CREATE VIEW GuardianLivePlaylistPath AS
 WITH RECURSIVE ReverseOrder(id,parentListId,nextListId,title,distance) AS (
   SELECT id,parentListId,nextListId,title,
     CASE WHEN nextListId IS NULL THEN NULL ELSE 0 END FROM Playlist WHERE nextListId=0 OR nextListId IS NULL
   UNION ALL
   SELECT p.id,p.parentListId,p.nextListId,p.title,r.distance+1
   FROM Playlist p JOIN ReverseOrder r ON p.nextListId=r.id AND COALESCE(p.parentListId,0)=COALESCE(r.parentListId,0)
 ), Paths(id,path,depth) AS (
   SELECT id,CASE WHEN title IS NULL THEN '' ELSE title||';' END,1 FROM ReverseOrder WHERE COALESCE(parentListId,0)=0
   UNION ALL
   SELECT c.id,p.path||CASE WHEN c.title IS NULL THEN '' ELSE c.title||';' END,p.depth+1
   FROM ReverseOrder c JOIN Paths p ON c.parentListId=p.id
 ) SELECT p.id,NULLIF(p.path,'') AS path,
   ROW_NUMBER() OVER(ORDER BY p.depth DESC,r.distance,r.parentListId,r.nextListId,p.id) AS position
 FROM Paths p JOIN ReverseOrder r ON r.id=p.id;
 UPDATE GuardianCacheState SET dirty=1 WHERE id=1;`); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DROP VIEW IF EXISTS PlaylistPath;
 CREATE VIEW PlaylistPath AS
 SELECT id,path,position FROM MaterializedPlaylistPath WHERE (SELECT dirty FROM GuardianCacheState WHERE id=1)=0
 UNION ALL
 SELECT id,path,position FROM GuardianLivePlaylistPath WHERE (SELECT dirty FROM GuardianCacheState WHERE id=1)<>0;`); err != nil {
		return err
	}
	for _, event := range []string{"INSERT", "UPDATE", "DELETE"} {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`CREATE TRIGGER IF NOT EXISTS guardian_playlist_%s AFTER %s ON Playlist BEGIN UPDATE GuardianCacheState SET dirty=1 WHERE id=1; END`, strings.ToLower(event), event)); err != nil {
			return err
		}
	}
	var dirty int
	if err := tx.QueryRowContext(ctx, "SELECT dirty FROM GuardianCacheState WHERE id=1").Scan(&dirty); err != nil {
		return err
	}
	if dirty == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM MaterializedPlaylistPath;
 INSERT INTO MaterializedPlaylistPath(id,parentListId,nextListId,position,path)
 SELECT p.id,COALESCE(p.parentListId,0),COALESCE(p.nextListId,0),v.position,v.path
 FROM Playlist p JOIN GuardianLivePlaylistPath v ON v.id=p.id;`); err != nil {
		return err
	}
	var total, cached int
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM Playlist),(SELECT count(*) FROM MaterializedPlaylistPath)`).Scan(&total, &cached); err != nil {
		return err
	}
	if total != cached {
		return fmt.Errorf("playlist tree is not rooted: %d of %d cached", cached, total)
	}
	_, err = tx.ExecContext(ctx, "UPDATE GuardianCacheState SET dirty=0 WHERE id=1")
	return err
}

// HealPlaylistPersistence repairs unambiguous broken playlist parent
// persistence invariants in main-library databases (#336 S15, OLD DATA).
//
// Automatic mount repair promotes only non-persisted ancestor folders
// (isPersisted=0/NULL) that sit above an active persisted descendant
// (isPersisted!=0), restoring isPersisted=1 top-down to match stock Engine
// triggers without modifying isExplicitlyExported or promoting unrelated
// demoted siblings. It never promotes an ambiguous all-0/0 library (such as a
// sole intentionally demoted playlist) and never touches mixed-flag stock
// folder demotions (e.g. trigger_after_update_isPersistChild producing 0/0,
// 0/0, 0/1 with or without a live 1/1 sibling) or history databases (hm.db).
//
// On healthy and demoted libraries the check queries only Playlist — scanning
// at most O(N_playlists) rows (plus integer PRIMARY KEY parent lookups for
// non-root active rows) and avoiding PlaylistEntity and Track completely.
func HealPlaylistPersistence(db *sql.DB) (int, error) {
	return HealPlaylistPersistenceContext(context.Background(), db)
}

// HealPlaylistPersistenceContext runs HealPlaylistPersistence under ctx.
func HealPlaylistPersistenceContext(ctx context.Context, db *sql.DB) (int, error) {
	var fixed int
	err := transactionContext(ctx, db, func(tx *sql.Tx) error {
		var e error
		fixed, e = healPlaylistPersistence(ctx, tx, false)
		return e
	})
	return fixed, err
}

// RecoverStrippedPlaylists explicitly recovers an Engine DJ Desktop 5.0.0 Sync
// Manager export whose main-library Playlist rows all had isPersisted and
// isExplicitlyExported stripped to 0/NULL (#336 S15, OLD DATA).
//
// Because an all-0/0 library is indistinguishable on disk from a DJ
// intentionally demoting their last remaining playlist, this recovery runs
// only when explicitly requested by the user (MountOptions.RecoverStrippedPlaylists,
// engine-guardian --recover-playlists, or a one-shot
// <mount>/Engine Library/Database2/.recover-playlists marker file).
//
// The initial guard scans Playlist in O(N_playlists) worst case (stopping on
// the first positive flag when any row is flagged, scanning all N_playlists
// rows when the only flagged row is last or every row is 0/0) and avoids
// joining PlaylistEntity or Track whenever any positive flag is present. Only
// when every Playlist row in a main (non-history) library is 0/NULL does it
// INNER JOIN Playlist and Track to promote locally populated playlists (whose
// databaseUuid matches Information.uuid or is empty) and their ancestor
// folders top-down to 1/1; empty deleted tombstones, foreign-drive stubs,
// orphan tracks, and NULL/dangling listId entities are never promoted. If the
// library already carries any positive flag, it falls back to repairing only
// unambiguous broken parent invariants.
func RecoverStrippedPlaylists(db *sql.DB) (int, error) {
	return RecoverStrippedPlaylistsContext(context.Background(), db)
}

// RecoverStrippedPlaylistsContext runs RecoverStrippedPlaylists under ctx.
func RecoverStrippedPlaylistsContext(ctx context.Context, db *sql.DB) (int, error) {
	var fixed int
	err := transactionContext(ctx, db, func(tx *sql.Tx) error {
		var e error
		fixed, e = healPlaylistPersistence(ctx, tx, true)
		return e
	})
	return fixed, err
}

const (
	// brokenParentExistsQuery checks strictly on Playlist whether any active
	// (isPersisted != 0) non-root row sits under a non-persisted parent.
	// Worst-case cost is bounded by Playlist rows (O(N_playlists) scans with
	// integer PRIMARY KEY parent lookups) and never joins PlaylistEntity/Track.
	brokenParentExistsQuery = `SELECT EXISTS(
		SELECT 1
		FROM Playlist c
		INNER JOIN Playlist p ON p.id = c.parentListId
		WHERE COALESCE(c.parentListId, 0) <> 0
		  AND COALESCE(c.isPersisted, 0) <> 0
		  AND COALESCE(p.isPersisted, 0) = 0
	)`

	// strippedGuardQuery checks strictly on Playlist whether any row exists and
	// whether any row carries a positive persistence/export flag. Worst-case
	// cost is O(N_playlists) rows when the only flagged row is last or all rows
	// are 0/0, while still avoiding PlaylistEntity/Track joins whenever a flag
	// is present.
	strippedGuardQuery = `SELECT
		EXISTS(SELECT 1 FROM Playlist),
		EXISTS(SELECT 1 FROM Playlist WHERE COALESCE(isPersisted, 0) <> 0 OR COALESCE(isExplicitlyExported, 0) <> 0)`
)

func healPlaylistPersistence(ctx context.Context, tx *sql.Tx, recoverStripped bool) (int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cols, err := columns(ctx, tx, "Playlist")
	if err != nil {
		return 0, err
	}
	if _, ok := cols["ispersisted"]; !ok {
		return 0, nil
	}
	if _, ok := cols["isexplicitlyexported"]; !ok {
		return 0, nil
	}

	if recoverStripped {
		var hasAny, hasFlagged bool
		if err := tx.QueryRowContext(ctx, strippedGuardQuery).Scan(&hasAny, &hasFlagged); err != nil {
			return 0, err
		}
		if !hasAny {
			return 0, nil
		}
		if !hasFlagged {
			return recoverAllZeroPlaylistsTx(ctx, tx)
		}
	}

	return healBrokenPlaylistParentsTx(ctx, tx)
}

func healBrokenPlaylistParentsTx(ctx context.Context, tx *sql.Tx) (int, error) {
	var hasBrokenParent bool
	if err := tx.QueryRowContext(ctx, brokenParentExistsQuery).Scan(&hasBrokenParent); err != nil {
		return 0, err
	}
	if !hasBrokenParent {
		return 0, nil
	}

	// S15 applies strictly to main libraries (m.db), never history databases
	// (hm.db), even if Heal or HealPlaylistPersistence is invoked directly.
	hasHistory, err := mainTableExists(ctx, tx, "Historylist")
	if err != nil {
		return 0, err
	}
	if hasHistory {
		return 0, nil
	}

	rows, err := tx.QueryContext(ctx, "SELECT id, COALESCE(parentListId, 0), COALESCE(isPersisted, 0) FROM Playlist ORDER BY id")
	if err != nil {
		return 0, err
	}
	parent := make(map[int64]int64)
	persisted := make(map[int64]bool)
	var active []int64
	for rows.Next() {
		var id, parentID int64
		var p int
		if err := rows.Scan(&id, &parentID, &p); err != nil {
			rows.Close()
			return 0, err
		}
		parent[id] = parentID
		if p != 0 {
			persisted[id] = true
			active = append(active, id)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	toHeal := make(map[int64]bool)
	for _, id := range active {
		seen := map[int64]bool{id: true}
		for cur := parent[id]; cur != 0 && !seen[cur]; cur = parent[cur] {
			seen[cur] = true
			if _, ok := parent[cur]; !ok {
				break
			}
			if !persisted[cur] {
				toHeal[cur] = true
			}
		}
	}
	if len(toHeal) == 0 {
		return 0, nil
	}

	ids := sortTopDownByDepth(toHeal, parent)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, "UPDATE Playlist SET isPersisted=1 WHERE id=?", id); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

func recoverAllZeroPlaylistsTx(ctx context.Context, tx *sql.Tx) (int, error) {
	// S15 applies strictly to main libraries (m.db), never history databases
	// (hm.db), even if RecoverStrippedPlaylists is invoked directly.
	hasHistory, err := mainTableExists(ctx, tx, "Historylist")
	if err != nil {
		return 0, err
	}
	if hasHistory {
		return 0, nil
	}

	var localUUID string
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(uuid, '') FROM Information LIMIT 1").Scan(&localUUID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	rows, err := tx.QueryContext(ctx, "SELECT id, COALESCE(parentListId, 0) FROM Playlist ORDER BY id")
	if err != nil {
		return 0, err
	}
	parent := make(map[int64]int64)
	for rows.Next() {
		var id, parentID int64
		if err := rows.Scan(&id, &parentID); err != nil {
			rows.Close()
			return 0, err
		}
		parent[id] = parentID
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	if len(parent) == 0 {
		return 0, nil
	}

	// INNER JOIN Playlist excludes PlaylistEntity.listId IS NULL and dangling
	// list references before scanning int64 IDs; INNER JOIN Track excludes
	// orphan memberships pointing to nonexistent tracks.
	popRows, err := tx.QueryContext(ctx, `SELECT DISTINCT p.id
		FROM PlaylistEntity pe
		INNER JOIN Playlist p ON p.id = pe.listId
		INNER JOIN Track t ON t.id = pe.trackId
		WHERE COALESCE(pe.databaseUuid, '') = '' OR pe.databaseUuid = ?`, localUUID)
	if err != nil {
		return 0, err
	}
	populated := make([]int64, 0)
	toHeal := make(map[int64]bool)
	for popRows.Next() {
		var listID int64
		if err := popRows.Scan(&listID); err != nil {
			popRows.Close()
			return 0, err
		}
		if !toHeal[listID] {
			toHeal[listID] = true
			populated = append(populated, listID)
		}
	}
	if err := popRows.Err(); err != nil {
		popRows.Close()
		return 0, err
	}
	popRows.Close()
	if len(toHeal) == 0 {
		return 0, nil
	}

	// Promote every ancestor folder of each populated playlist before issuing
	// any UPDATE so stock trigger_after_update_isPersistParent does not flip
	// ancestor rows before both flags are restored top-down.
	for _, id := range populated {
		seen := map[int64]bool{id: true}
		for cur := parent[id]; cur != 0 && !seen[cur]; cur = parent[cur] {
			seen[cur] = true
			if _, ok := parent[cur]; !ok {
				break
			}
			toHeal[cur] = true
		}
	}

	ids := sortTopDownByDepth(toHeal, parent)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, "UPDATE Playlist SET isPersisted=1, isExplicitlyExported=1 WHERE id=?", id); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

func sortTopDownByDepth(toHeal map[int64]bool, parent map[int64]int64) []int64 {
	depth := make(map[int64]int, len(toHeal))
	ids := make([]int64, 0, len(toHeal))
	for id := range toHeal {
		ids = append(ids, id)
		d := 0
		seen := map[int64]bool{id: true}
		for cur := parent[id]; cur != 0 && !seen[cur]; cur = parent[cur] {
			seen[cur] = true
			if _, ok := parent[cur]; !ok {
				break
			}
			d++
		}
		depth[id] = d
	}
	sort.Slice(ids, func(i, j int) bool {
		if depth[ids[i]] != depth[ids[j]] {
			return depth[ids[i]] < depth[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids
}
