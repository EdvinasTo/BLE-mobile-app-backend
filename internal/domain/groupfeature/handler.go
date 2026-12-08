package groupfeature

import (
	"net/http"
	"strconv"
	"strings"

	"nectere/internal/httpx"
	"nectere/internal/identity"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ db *pgxpool.Pool }

func NewHandler(db *pgxpool.Pool) *Handler { return &Handler{db: db} }

type Activity struct {
	ID          string `json:"id"`
	GroupID     string `json:"groupId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
type Availability struct {
	ID         string `json:"id"`
	ActivityID string `json:"activityId"`
	MemberID   string `json:"memberId"`
	Date       string `json:"date"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
	Note       string `json:"note"`
}

func principal(r *http.Request) (string, bool) {
	p, ok := identity.FromContext(r.Context())
	if !ok {
		return "", false
	}
	return p.ID, true
}
func (h *Handler) Activities(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	gid := r.PathValue("groupId")
	var allowed bool
	err := h.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id=$1 AND user_id=$2)`, gid, u).Scan(&allowed)
	if err != nil || !allowed {
		httpx.Error(w, 403, "group membership required")
		return
	}
	limit, offset := pagination(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := h.db.Query(r.Context(), `SELECT id,group_id,name,description FROM group_activities
		WHERE group_id=$1 AND ($2='' OR name ILIKE '%' || $2 || '%' OR description ILIKE '%' || $2 || '%')
		ORDER BY name LIMIT $3 OFFSET $4`, gid, q, limit, offset)
	if err != nil {
		httpx.Error(w, 500, "failed to list activities")
		return
	}
	defer rows.Close()
	out := []Activity{}
	for rows.Next() {
		var a Activity
		if err := rows.Scan(&a.ID, &a.GroupID, &a.Name, &a.Description); err != nil {
			httpx.Error(w, 500, "failed to list activities")
			return
		}
		out = append(out, a)
	}
	var total int
	if err := h.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM group_activities
		WHERE group_id=$1 AND ($2='' OR name ILIKE '%' || $2 || '%' OR description ILIKE '%' || $2 || '%')`, gid, q).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to count activities")
		return
	}
	setPageHeaders(w, r, len(out), total, limit, offset)
	httpx.JSON(w, 200, out)
}

func (h *Handler) GetActivity(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var a Activity
	err := h.db.QueryRow(r.Context(), `
		SELECT a.id, a.group_id, a.name, a.description
		FROM group_activities a
		JOIN group_members gm ON gm.group_id = a.group_id
		WHERE a.id = $1 AND gm.user_id = $2
	`, r.PathValue("id"), u).Scan(&a.ID, &a.GroupID, &a.Name, &a.Description)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "activity not found")
		return
	}

	httpx.JSON(w, http.StatusOK, a)
}

func (h *Handler) CreateActivity(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	gid := r.PathValue("groupId")
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Name) == "" {
		httpx.Error(w, 400, "name is required")
		return
	}
	var owner string
	err := h.db.QueryRow(r.Context(), `SELECT owner_id FROM groups_table WHERE id=$1`, gid).Scan(&owner)
	if err != nil || owner != u {
		httpx.Error(w, 403, "only the group owner can create activities")
		return
	}
	id := uuid.NewString()
	a := Activity{ID: id, GroupID: gid, Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description)}
	if err = h.db.QueryRow(r.Context(), `INSERT INTO group_activities(id,group_id,name,description) VALUES($1,$2,$3,$4) RETURNING id,group_id,name,description`, id, gid, a.Name, a.Description).Scan(&a.ID, &a.GroupID, &a.Name, &a.Description); err != nil {
		httpx.Error(w, 400, "failed to create activity")
		return
	}
	httpx.JSON(w, 201, a)
}
func (h *Handler) UpdateActivity(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	id := r.PathValue("id")
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Name) == "" {
		httpx.Error(w, 400, "name is required")
		return
	}
	var a Activity
	err := h.db.QueryRow(r.Context(), `UPDATE group_activities a SET name=$2,description=$3 WHERE a.id=$1 AND EXISTS(SELECT 1 FROM groups_table g WHERE g.id=a.group_id AND g.owner_id=$4) RETURNING a.id,a.group_id,a.name,a.description`, id, strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), u).Scan(&a.ID, &a.GroupID, &a.Name, &a.Description)
	if err != nil {
		httpx.Error(w, 403, "only the group owner can update this activity")
		return
	}
	httpx.JSON(w, 200, a)
}
func (h *Handler) DeleteActivity(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	tag, err := h.db.Exec(r.Context(), `DELETE FROM group_activities a WHERE a.id=$1 AND EXISTS(SELECT 1 FROM groups_table g WHERE g.id=a.group_id AND g.owner_id=$2)`, r.PathValue("id"), u)
	if err != nil {
		httpx.Error(w, 500, "failed to delete activity")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, 403, "only the group owner can delete an activity")
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) ListAvailability(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	gid := r.PathValue("groupId")
	var allowed bool
	err := h.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id=$1 AND user_id=$2)`, gid, u).Scan(&allowed)
	if err != nil || !allowed {
		httpx.Error(w, 403, "group membership required")
		return
	}
	limit, offset := pagination(r)
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	activityID := strings.TrimSpace(r.URL.Query().Get("activityId"))
	if pathActivityID := strings.TrimSpace(r.PathValue("activityId")); pathActivityID != "" {
		activityID = pathActivityID
	}
	rows, err := h.db.Query(r.Context(), `SELECT av.id,av.activity_id,av.member_id,av.date::text,av.start_time::text,av.end_time::text,av.note
		FROM group_availability av JOIN group_activities a ON a.id=av.activity_id
		WHERE a.group_id=$1 AND ($2='' OR av.date=NULLIF($2,'')::date) AND ($3='' OR av.activity_id=NULLIF($3,'')::uuid)
		ORDER BY av.date,av.start_time LIMIT $4 OFFSET $5`, gid, date, activityID, limit, offset)
	if err != nil {
		httpx.Error(w, 500, "failed to list availability")
		return
	}
	defer rows.Close()
	out := []Availability{}
	for rows.Next() {
		var a Availability
		if err := rows.Scan(&a.ID, &a.ActivityID, &a.MemberID, &a.Date, &a.StartTime, &a.EndTime, &a.Note); err != nil {
			httpx.Error(w, 500, "failed to list availability")
			return
		}
		out = append(out, a)
	}
	var total int
	if err := h.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM group_availability av
		JOIN group_activities a ON a.id=av.activity_id
		WHERE a.group_id=$1 AND ($2='' OR av.date=NULLIF($2,'')::date)
		  AND ($3='' OR av.activity_id=NULLIF($3,'')::uuid)`, gid, date, activityID).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to count availability")
		return
	}
	setPageHeaders(w, r, len(out), total, limit, offset)
	httpx.JSON(w, 200, out)
}

func (h *Handler) GetAvailability(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var a Availability
	err := h.db.QueryRow(r.Context(), `
		SELECT av.id, av.activity_id, av.member_id, av.date::text,
		       av.start_time::text, av.end_time::text, av.note
		FROM group_availability av
		JOIN group_activities ga ON ga.id = av.activity_id
		JOIN group_members gm ON gm.group_id = ga.group_id
		WHERE av.id = $1 AND gm.user_id = $2
	`, r.PathValue("id"), u).Scan(
		&a.ID, &a.ActivityID, &a.MemberID, &a.Date,
		&a.StartTime, &a.EndTime, &a.Note,
	)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "availability not found")
		return
	}

	httpx.JSON(w, http.StatusOK, a)
}

func (h *Handler) CreateAvailability(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	gid := r.PathValue("groupId")
	var in struct {
		ActivityID string `json:"activityId"`
		MemberID   string `json:"memberId"`
		Date       string `json:"date"`
		StartTime  string `json:"startTime"`
		EndTime    string `json:"endTime"`
		Note       string `json:"note"`
	}
	if httpx.Decode(r, &in) != nil || in.ActivityID == "" || in.MemberID == "" || in.Date == "" || in.StartTime == "" || in.EndTime == "" {
		httpx.Error(w, 400, "activityId, memberId, date, startTime and endTime are required")
		return
	}
	if in.MemberID != u {
		httpx.Error(w, 403, "you can only create your own availability")
		return
	}
	var a Availability
	err := h.db.QueryRow(r.Context(), `INSERT INTO group_availability(id,activity_id,member_id,date,start_time,end_time,note) SELECT $1,$2,$3,$4::date,$5::time,$6::time,$7 WHERE EXISTS(SELECT 1 FROM group_activities a JOIN group_members gm ON gm.group_id=a.group_id WHERE a.id=$2 AND a.group_id=$8 AND gm.user_id=$3) AND $6::time>$5::time RETURNING id,activity_id,member_id,date::text,start_time::text,end_time::text,note`, uuid.NewString(), in.ActivityID, in.MemberID, in.Date, in.StartTime, in.EndTime, in.Note, gid).Scan(&a.ID, &a.ActivityID, &a.MemberID, &a.Date, &a.StartTime, &a.EndTime, &a.Note)
	if err != nil {
		httpx.Error(w, 400, "invalid availability or activity/group/member mismatch")
		return
	}
	httpx.JSON(w, 201, a)
}
func (h *Handler) UpdateAvailability(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	id := r.PathValue("id")
	var in struct {
		Date      string `json:"date"`
		StartTime string `json:"startTime"`
		EndTime   string `json:"endTime"`
		Note      string `json:"note"`
	}
	if httpx.Decode(r, &in) != nil || in.Date == "" || in.StartTime == "" || in.EndTime == "" {
		httpx.Error(w, 400, "date, startTime and endTime are required")
		return
	}
	var a Availability
	err := h.db.QueryRow(r.Context(), `UPDATE group_availability SET date=$2::date,start_time=$3::time,end_time=$4::time,note=$5 WHERE id=$1 AND member_id=$6 AND $4::time>$3::time RETURNING id,activity_id,member_id,date::text,start_time::text,end_time::text,note`, id, in.Date, in.StartTime, in.EndTime, in.Note, u).Scan(&a.ID, &a.ActivityID, &a.MemberID, &a.Date, &a.StartTime, &a.EndTime, &a.Note)
	if err != nil {
		httpx.Error(w, 403, "only the owner can update this availability")
		return
	}
	httpx.JSON(w, 200, a)
}
func (h *Handler) DeleteAvailability(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, 401, "unauthorized")
		return
	}
	tag, err := h.db.Exec(r.Context(), `DELETE FROM group_availability WHERE id=$1 AND member_id=$2`, r.PathValue("id"), u)
	if err != nil {
		httpx.Error(w, 500, "failed to delete availability")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, 403, "you can only delete your own availability")
		return
	}
	w.WriteHeader(204)
}

func (h *Handler) GroupOverview(w http.ResponseWriter, r *http.Request) {
	u, ok := principal(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	gid := r.PathValue("groupId")
	var g struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		OwnerID   string `json:"ownerId"`
		CreatedAt string `json:"createdAt"`
	}
	err := h.db.QueryRow(r.Context(), `
		SELECT g.id, g.name, g.owner_id, g.created_at::text
		FROM groups_table g
		JOIN group_members gm ON gm.group_id = g.id
		WHERE g.id = $1 AND gm.user_id = $2
	`, gid, u).Scan(&g.ID, &g.Name, &g.OwnerID, &g.CreatedAt)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "group not found")
		return
	}
	activities := make([]map[string]any, 0)
	rows, err := h.db.Query(r.Context(), `
		SELECT id, name, description, created_at::text
		FROM group_activities WHERE group_id = $1 ORDER BY created_at DESC
	`, gid)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load activities")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var a Activity
		var created string
		if err := rows.Scan(&a.ID, &a.Name, &a.Description, &created); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load activities")
			return
		}
		a.GroupID = gid
		availability := make([]Availability, 0)
		avRows, err := h.db.Query(r.Context(), `
			SELECT av.id, av.activity_id, av.member_id, av.date::text,
			       av.start_time::text, av.end_time::text, av.note
			FROM group_availability av
			WHERE av.activity_id = $1
			ORDER BY av.date, av.start_time
		`, a.ID)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to load availabilities")
			return
		}
		for avRows.Next() {
			var av Availability
			if err := avRows.Scan(&av.ID, &av.ActivityID, &av.MemberID, &av.Date, &av.StartTime, &av.EndTime, &av.Note); err != nil {
				avRows.Close()
				httpx.Error(w, http.StatusInternalServerError, "failed to load availabilities")
				return
			}
			availability = append(availability, av)
		}
		if err := avRows.Err(); err != nil {
			avRows.Close()
			httpx.Error(w, http.StatusInternalServerError, "failed to load availabilities")
			return
		}
		avRows.Close()
		activities = append(activities, map[string]any{
			"id": a.ID, "groupId": gid, "name": a.Name, "description": a.Description,
			"createdAt": created, "availabilities": availability,
			"_links": map[string]string{
				"self":           "/api/activities/" + a.ID,
				"availabilities": "/api/groups/" + gid + "/activities/" + a.ID + "/availabilities",
				"group":          "/api/groups/" + gid,
			},
		})
	}
	if err := rows.Err(); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load activities")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"id": g.ID, "name": g.Name, "ownerId": g.OwnerID, "createdAt": g.CreatedAt,
		"activities": activities,
		"_links": map[string]string{
			"self":           "/api/groups/" + gid,
			"activities":     "/api/groups/" + gid + "/activities",
			"availabilities": "/api/groups/" + gid + "/activities",
			"members":        "/api/groups/" + gid + "/members",
			"collection":     "/api/groups",
		},
	})
}

func pagination(r *http.Request) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

func setPageHeaders(w http.ResponseWriter, r *http.Request, pageItems, total, limit, offset int) {
	w.Header().Set("X-Page-Limit", strconv.Itoa(limit))
	w.Header().Set("X-Page-Offset", strconv.Itoa(offset))
	w.Header().Set("X-Page-Items", strconv.Itoa(pageItems))
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	base := r.URL.Path
	query := r.URL.Query()
	query.Set("limit", strconv.Itoa(limit))
	firstQuery := r.URL.Query()
	firstQuery.Set("limit", strconv.Itoa(limit))
	firstQuery.Set("offset", "0")
	query.Set("offset", strconv.Itoa(offset+limit))
	next := base + "?" + query.Encode()
	query.Set("offset", strconv.Itoa(max(0, offset-limit)))
	prev := base + "?" + query.Encode()
	links := []string{`<` + base + `?` + firstQuery.Encode() + `>; rel="first"`}
	if offset+pageItems < total {
		links = append(links, `<`+next+`>; rel="next"`)
	}
	if offset > 0 {
		links = append(links, `<`+prev+`>; rel="prev"`)
	}
	w.Header().Set("Link", strings.Join(links, ", "))
}
