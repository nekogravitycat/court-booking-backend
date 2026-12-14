package tests

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func childBody(name string, extra map[string]any) map[string]any {
	body := map[string]any{"name": name, "birth_date": "2018-05-01", "gender": "female"}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func createChildOK(t *testing.T, u coachUser, name string) string {
	w := executeRequest("POST", "/v1/me/children", childBody(name, nil), u.Token)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	return jsonBody[map[string]any](t, w.Body.Bytes())["id"].(string)
}

func enrollChild(courseID, childID string, u coachUser, extra map[string]any) (int, []byte) {
	body := map[string]any{"child_id": childID}
	for k, v := range extra {
		body[k] = v
	}
	w := executeRequest("POST", "/v1/courses/"+courseID+"/enrollments", body, u.Token)
	return w.Code, w.Body.Bytes()
}

func enrollChildOK(t *testing.T, courseID, childID string, u coachUser) string {
	code, body := enrollChild(courseID, childID, u, nil)
	require.Equal(t, http.StatusCreated, code, string(body))
	return jsonBody[map[string]any](t, body)["id"].(string)
}

func TestChildProfiles(t *testing.T) {
	clearTables()
	parent := newCoachUser(t, "parent", false)
	other := newCoachUser(t, "other", false)
	sportID := getSportID(t, "BADMINTON")

	assert.Equal(t, http.StatusUnauthorized, executeRequest("GET", "/v1/me/children", nil, "").Code)
	for name, body := range map[string]map[string]any{
		"blank name":   childBody("   ", nil),
		"long name":    childBody(string(make([]rune, 51)), nil),
		"future birth": childBody("A", map[string]any{"birth_date": "2999-01-01"}),
		"bad date":     childBody("A", map[string]any{"birth_date": "8"}),
		"bad gender":   childBody("A", map[string]any{"gender": "x"}),
		"no birth":     {"name": "A", "gender": "male"},
	} {
		w := executeRequest("POST", "/v1/me/children", body, parent.Token)
		assert.Equal(t, http.StatusBadRequest, w.Code, name+": "+w.Body.String())
	}

	id := createChildOK(t, parent, " Mia ")
	path := "/v1/me/children/" + id
	w := executeRequest("GET", path, nil, parent.Token)
	require.Equal(t, http.StatusOK, w.Code)
	got := jsonBody[map[string]any](t, w.Body.Bytes())
	assert.Equal(t, "Mia", got["name"])
	assert.Equal(t, "2018-05-01", got["birth_date"])
	assert.Greater(t, got["age"], float64(0))

	// Another account can neither see nor change the child.
	assert.Equal(t, http.StatusNotFound, executeRequest("GET", path, nil, other.Token).Code)
	assert.Equal(t, http.StatusNotFound, executeRequest("PATCH", path, map[string]any{"name": "X"}, other.Token).Code)
	assert.Equal(t, http.StatusNotFound, executeRequest("DELETE", path, nil, other.Token).Code)
	assert.Equal(t, http.StatusNotFound, executeRequest("PUT", path+"/skill-levels/"+sportID, map[string]any{"skill_level": 1}, other.Token).Code)
	assert.Equal(t, http.StatusNotFound, executeRequest("GET", path+"/skill-levels", nil, other.Token).Code)

	w = executeRequest("PATCH", path, map[string]any{"name": "Mimi"}, parent.Token)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "female", jsonBody[map[string]any](t, w.Body.Bytes())["gender"], "unset fields are unchanged")

	assert.Equal(t, http.StatusBadRequest, executeRequest("PUT", path+"/skill-levels/"+sportID, map[string]any{"skill_level": 99}, parent.Token).Code)
	require.Equal(t, http.StatusOK, executeRequest("PUT", path+"/skill-levels/"+sportID, map[string]any{"skill_level": 1}, parent.Token).Code)
	w = executeRequest("GET", path+"/skill-levels", nil, parent.Token)
	assert.EqualValues(t, 1, jsonBody[map[string]any](t, w.Body.Bytes())["total"])
	assert.Equal(t, http.StatusNoContent, executeRequest("DELETE", path+"/skill-levels/"+sportID, nil, parent.Token).Code)
	assert.Equal(t, http.StatusNotFound, executeRequest("DELETE", path+"/skill-levels/"+sportID, nil, parent.Token).Code)

	for i := 1; i < 10; i++ {
		createChildOK(t, parent, "Kid")
	}
	assert.Equal(t, http.StatusConflict, executeRequest("POST", "/v1/me/children", childBody("Eleventh", nil), parent.Token).Code)

	require.Equal(t, http.StatusNoContent, executeRequest("DELETE", path, nil, parent.Token).Code)
	assert.Equal(t, http.StatusNotFound, executeRequest("GET", path, nil, parent.Token).Code)
	createChildOK(t, parent, "Replacement")
}

func TestChildEnrollment(t *testing.T) {
	clearTables()
	admin := newCoachUser(t, "admin", true)
	sportID := getSportID(t, "BADMINTON")
	coach := makeApprovedCoach(t, "coach", admin, sportID)
	parent := newCoachUser(t, "parent", false)
	other := newCoachUser(t, "other", false)
	mia := createChildOK(t, parent, "Mia")
	leo := createChildOK(t, parent, "Leo")
	require.Equal(t, http.StatusOK, executeRequest("PUT", "/v1/me/children/"+mia+"/skill-levels/"+sportID, map[string]any{"skill_level": 2}, parent.Token).Code)

	course := createCourseOK(t, coach.Token, courseBody(sportID, map[string]any{"capacity": 10}))
	courseID := course["id"].(string)

	code, _ := enrollChild(courseID, mia, other, nil)
	assert.Equal(t, http.StatusNotFound, code, "cannot enroll another account's child")
	code, _ = enrollChild(courseID, uuid.NewString(), parent, nil)
	assert.Equal(t, http.StatusNotFound, code)

	// The guardian and each child hold separate seats.
	own := enrollOK(t, courseID, parent, "")
	miaSeat := enrollChildOK(t, courseID, mia, parent)
	enrollChildOK(t, courseID, leo, parent)
	code, _ = enrollChild(courseID, mia, parent, nil)
	assert.Equal(t, http.StatusConflict, code, "one active seat per child")

	w := executeRequest("GET", "/v1/enrollments/"+miaSeat, nil, coach.Token)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	got := jsonBody[map[string]any](t, w.Body.Bytes())
	assert.Equal(t, mia, got["child_id"])
	student := got["student"].(map[string]any)
	assert.Equal(t, "Mia", student["display_name"])
	assert.EqualValues(t, 2, student["skill_level"], "the child's level, not the guardian's")
	assert.NotNil(t, student["guardian_name"])
	assert.Equal(t, "female", student["child"].(map[string]any)["gender"])
	assert.Equal(t, http.StatusNotFound, executeRequest("GET", "/v1/enrollments/"+miaSeat, nil, other.Token).Code)

	w = executeRequest("GET", "/v1/courses/"+courseID, nil, parent.Token)
	detail := jsonBody[map[string]any](t, w.Body.Bytes())
	assert.Equal(t, own, detail["my_enrollment_id"])
	assert.Len(t, detail["my_child_enrollments"], 2)
	assert.EqualValues(t, 3, detail["enrolled_count"])

	w = executeRequest("GET", "/v1/courses/"+courseID, nil, "")
	assert.NotContains(t, w.Body.String(), "Mia", "child names are never public")

	// Course-wide notices reach the guardian once.
	require.Equal(t, http.StatusOK, executeRequest("PATCH", "/v1/courses/"+courseID, map[string]any{"venue_name": "Hall B"}, coach.Token).Code)
	assert.Equal(t, 1, countNotifications(t, parent.ID, "course_updated"))
	require.Equal(t, http.StatusOK, executeRequest("PATCH", "/v1/courses/"+courseID, map[string]any{"status": "cancelled"}, coach.Token).Code)
	assert.Equal(t, 1, countNotifications(t, parent.ID, "course_cancelled"))
}

func TestChildRemovalAndCoachParent(t *testing.T) {
	clearTables()
	admin := newCoachUser(t, "admin", true)
	sportID := getSportID(t, "BADMINTON")
	coach := makeApprovedCoach(t, "coach", admin, sportID)
	kid := createChildOK(t, coach, "Coach Kid")
	course := createCourseOK(t, coach.Token, courseBody(sportID, nil))
	courseID := course["id"].(string)

	assert.Equal(t, http.StatusForbidden, executeRequest("POST", "/v1/courses/"+courseID+"/enrollments", nil, coach.Token).Code)
	seat := enrollChildOK(t, courseID, kid, coach)
	assert.Equal(t, http.StatusConflict, executeRequest("DELETE", "/v1/me/children/"+kid, nil, coach.Token).Code)

	// A coach cannot review or complain about themselves through their child's seat.
	_, err := testPool.Exec(context.Background(),
		`INSERT INTO public.session_attendances (session_id, enrollment_id, status) VALUES ($1, $2, 'present')`, sessionIDs(course)[0], seat)
	require.NoError(t, err)
	w := executeRequest("POST", "/v1/enrollments/"+seat+"/review", map[string]any{"rating": 5}, coach.Token)
	assert.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
	w = executeRequest("POST", "/v1/complaints", map[string]any{"enrollment_id": seat, "category": "other", "description": "x"}, coach.Token)
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	// Once the course is over for the child, removal is allowed and history keeps the name.
	require.Equal(t, http.StatusOK, executeRequest("PATCH", "/v1/courses/"+courseID, map[string]any{"status": "cancelled"}, coach.Token).Code)
	require.Equal(t, http.StatusNoContent, executeRequest("DELETE", "/v1/me/children/"+kid, nil, coach.Token).Code)
	w = executeRequest("GET", "/v1/enrollments/"+seat, nil, coach.Token)
	assert.Equal(t, "Coach Kid", jsonBody[map[string]any](t, w.Body.Bytes())["student"].(map[string]any)["display_name"])
	code, _ := enrollChild(createCourseOK(t, coach.Token, courseBody(sportID, nil))["id"].(string), kid, coach, nil)
	assert.Equal(t, http.StatusNotFound, code, "a removed child cannot be enrolled")
}

func TestChildLeaveMakeupAndPayment(t *testing.T) {
	f := newAttendanceFixture(t)
	parent := newCoachUser(t, "parent", false)
	mia := createChildOK(t, parent, "Mia")
	leo := createChildOK(t, parent, "Leo")
	classA, classB := f.classA["id"].(string), f.classB["id"].(string)
	miaSeat := enrollChildOK(t, classA, mia, parent)
	leoSeat := enrollChildOK(t, classA, leo, parent)
	path := "/v1/sessions/" + f.sessionsA[0] + "/leave-requests"

	w := executeRequest("POST", path, nil, parent.Token)
	assert.Equal(t, http.StatusBadRequest, w.Code, "two seats: the attendee must be named: "+w.Body.String())
	assert.Equal(t, http.StatusNotFound, executeRequest("POST", path, map[string]any{"enrollment_id": uuid.NewString()}, parent.Token).Code)

	w = executeRequest("POST", path, map[string]any{"enrollment_id": miaSeat}, parent.Token)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	leave := jsonBody[map[string]any](t, w.Body.Bytes())
	assert.Equal(t, mia, leave["child_id"])
	assert.Equal(t, "Mia", leave["student"].(map[string]any)["name"])

	// A sibling attending the target class does not stop this child from making up there.
	require.NoError(t, testPool.QueryRow(context.Background(),
		"UPDATE public.courses SET capacity = 5 WHERE id = $1 RETURNING id", classB).Scan(new(string)))
	enrollChildOK(t, classB, leo, parent)
	w = executeRequest("GET", "/v1/leave-requests/"+leave["id"].(string)+"/makeup-options", nil, parent.Token)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Len(t, jsonBody[map[string]any](t, w.Body.Bytes())["options"], 2)

	w = executeRequest("GET", "/v1/sessions/"+f.sessionsA[0]+"/attendance", nil, f.coach.Token)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	names := []any{}
	for _, it := range jsonBody[map[string]any](t, w.Body.Bytes())["items"].([]any) {
		names = append(names, it.(map[string]any)["display_name"])
	}
	assert.Equal(t, []any{"Leo", "Mia"}, names)

	// Each child's seat is paid for on its own, and messages say which child.
	paid := createCourseOK(t, f.coach.Token, paidBody(f.sportID, nil))["id"].(string)
	code, body := enrollChild(paid, mia, parent, map[string]any{"payment_method": "transfer"})
	require.Equal(t, http.StatusCreated, code, string(body))
	seat := jsonBody[map[string]any](t, body)["id"].(string)
	w = executeRequest("POST", "/v1/enrollments/"+seat+"/transfer-reports", map[string]any{"last5": "12345"}, parent.Token)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	report := jsonBody[map[string]any](t, w.Body.Bytes())["id"].(string)
	w = executeRequest("POST", "/v1/transfer-reports/"+report+"/review", map[string]any{"decision": "approve"}, f.coach.Token)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var content string
	require.NoError(t, testPool.QueryRow(context.Background(),
		"SELECT content FROM public.notifications WHERE user_id = $1 AND type = 'transfer_approved'", parent.ID).Scan(&content))
	assert.Contains(t, content, "(Mia)")
	assert.NotEmpty(t, leoSeat)
}
