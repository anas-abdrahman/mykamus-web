package feature_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/dictionary"
	"app/modules/learning/assessment"
	"app/modules/learning/progress"
)

// world is a test's database with its queries and a learner.
type world struct {
	t       *testing.T
	ctx     context.Context
	q       *queries.Queries
	learner int64
}

func newWorld(t *testing.T) world {
	t.Helper()
	client := open(t)
	ctx := client.Context()
	return world{t: t, ctx: ctx, q: repository.Queries(ctx), learner: account(client, models.Learner)}
}

func account(client *laraveltest.Client, role models.Role) int64 {
	user := client.Create(factories.User, func(u *models.User) { u.Role = role })
	return user.ID
}

func must[T any](t *testing.T) func(T, error) T {
	return func(value T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func (w world) ok(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}

// refused checks that the database itself rejects something. A failed statement ends a PostgreSQL transaction, so it
// runs inside one of its own.
func (w world) refused(what string, attempt func(context.Context, *queries.Queries) error) {
	w.t.Helper()
	err := db.Transaction(w.ctx, func(ctx context.Context) error {
		return attempt(ctx, repository.Queries(ctx))
	})
	if err == nil {
		w.t.Errorf("the database accepted %s", what)
	}
}

func (w world) asset() int64 {
	w.t.Helper()
	return must[int64](w.t)(w.q.CreateAsset(w.ctx, queries.CreateAssetParams{
		Kind: "audio", Disk: "s3", ObjectKey: "audio/" + time.Now().Format("150405.000000000") + ".m4a",
		MimeType: "audio/mp4", SizeBytes: 100,
	}))
}

func TestCoursesShareLessons(t *testing.T) {
	w := newWorld(t)
	id := must[int64](t)

	lesson := id(w.q.CreateLesson(w.ctx, queries.CreateLessonParams{Slug: "greetings", TargetLanguageCode: "ar", LevelCode: repository.Text("A1"), Status: "published"}))
	for language, title := range map[string]string{"ms": "Ucapan", "en": "Greetings"} {
		w.ok(w.q.SetLessonText(w.ctx, queries.SetLessonTextParams{LessonID: lesson, LanguageCode: language, Title: title}))
	}
	objective := id(w.q.CreateObjective(w.ctx, queries.CreateObjectiveParams{LessonID: lesson}))
	w.ok(w.q.SetObjectiveText(w.ctx, queries.SetObjectiveTextParams{ObjectiveID: objective, LanguageCode: "ms", Text: "Memberi salam"}))
	w.ok(w.q.AddLessonBlock(w.ctx, queries.AddLessonBlockParams{LessonID: lesson, Kind: "word", EntryID: repository.ID(1)}))
	w.ok(w.q.AddLessonBlock(w.ctx, queries.AddLessonBlockParams{LessonID: lesson, Position: 1, Kind: "text", LanguageCode: repository.Text("en"), Body: "Say hello."}))

	path := id(w.q.CreatePath(w.ctx, queries.CreatePathParams{Slug: "start", Status: "published"}))
	for position, slug := range []string{"arabic-1", "travel"} {
		course := id(w.q.CreateCourse(w.ctx, queries.CreateCourseParams{Slug: slug, TargetLanguageCode: "ar", Status: "published"}))
		w.ok(w.q.PlaceLesson(w.ctx, queries.PlaceLessonParams{CourseID: course, LessonID: lesson}))
		w.ok(w.q.PlaceCourse(w.ctx, queries.PlaceCourseParams{PathID: path, CourseID: course, Position: int16(position)}))

		lessons := must[[]queries.ListCourseLessonsRow](t)(w.q.ListCourseLessons(w.ctx, queries.ListCourseLessonsParams{CourseID: course, Language: "ms"}))
		if len(lessons) != 1 || lessons[0].Title.String != "Ucapan" {
			t.Errorf("lessons of %s = %+v", slug, lessons)
		}
	}
	if courses := must[[]queries.ListPathCoursesRow](t)(w.q.ListPathCourses(w.ctx, path)); len(courses) != 2 {
		t.Errorf("courses = %+v", courses)
	}
	// A Malay reader sees the word, not the English paragraph.
	blocks := must[[]queries.LearningLessonBlock](t)(w.q.ListLessonBlocks(w.ctx, queries.ListLessonBlocksParams{LessonID: lesson, Language: "ms"}))
	if len(blocks) != 1 || blocks[0].Kind != "word" {
		t.Errorf("blocks = %+v", blocks)
	}
	w.refused("a word block without a word", func(ctx context.Context, q *queries.Queries) error {
		return q.AddLessonBlock(ctx, queries.AddLessonBlockParams{LessonID: lesson, Position: 5, Kind: "word"})
	})

	deck := id(w.q.CreateDeck(w.ctx, queries.CreateDeckParams{OwnerID: w.learner, Title: "Kelas 4"}))
	w.ok(w.q.AddDeckEntry(w.ctx, queries.AddDeckEntryParams{DeckID: deck, EntryID: 2}))
	if entries := must[[]int64](t)(w.q.ListDeckEntries(w.ctx, deck)); len(entries) != 1 || entries[0] != 2 {
		t.Errorf("deck = %v", entries)
	}
}

func TestQuizAttemptsAreScoredAndKept(t *testing.T) {
	w := newWorld(t)
	id := must[int64](t)

	question := func(kind, prompt string) int64 {
		return id(w.q.CreateQuestion(w.ctx, queries.CreateQuestionParams{Type: kind, LanguageCode: "ms", Prompt: prompt}))
	}
	choice := question(assessment.MultipleChoice, "Apakah maksud كِتَاب?")
	right := id(w.q.AddOption(w.ctx, queries.AddOptionParams{QuestionID: choice, Text: "Buku", IsCorrect: true}))
	wrong := id(w.q.AddOption(w.ctx, queries.AddOptionParams{QuestionID: choice, Position: 1, Text: "Pena"}))
	typed := question(assessment.ShortAnswer, "Terangkan perkataan مَكْتَبَة.")
	w.ok(w.q.AddAcceptedAnswer(w.ctx, queries.AddAcceptedAnswerParams{QuestionID: typed, Text: "Perpustakaan"}))

	quiz := id(w.q.CreateQuiz(w.ctx, queries.CreateQuizParams{PassPercent: 60, Status: "published"}))
	w.ok(w.q.PlaceQuestion(w.ctx, queries.PlaceQuestionParams{QuizID: quiz, QuestionID: choice, Points: 2}))
	w.ok(w.q.PlaceQuestion(w.ctx, queries.PlaceQuestionParams{QuizID: quiz, QuestionID: typed, Position: 1, Points: 2}))

	// First try: wrong choice, right typed answer.
	first := id(assessment.Start(w.ctx, quiz, w.learner))
	result := must[assessment.Result](t)(assessment.Submit(w.ctx, first, w.learner, map[int64]assessment.Response{
		choice: {Options: []int64{wrong}}, typed: {Text: "perpustakaan."},
	}))
	if result != (assessment.Result{Score: 2, MaxScore: 4}) {
		t.Errorf("first try = %+v", result)
	}
	if _, err := assessment.Submit(w.ctx, first, w.learner, nil); !errors.Is(err, assessment.ErrClosed) {
		t.Errorf("submitted twice: %v", err)
	}

	// Second try: the typed answer needs a teacher.
	second := id(assessment.Start(w.ctx, quiz, w.learner))
	responses := map[int64]assessment.Response{choice: {Options: []int64{right}}, typed: {Text: "Tempat buku"}}
	if _, err := assessment.Submit(w.ctx, second, w.learner+1000, responses); !errors.Is(err, assessment.ErrNotYours) {
		t.Errorf("someone else's attempt: %v", err)
	}
	result = must[assessment.Result](t)(assessment.Submit(w.ctx, second, w.learner, responses))
	if result != (assessment.Result{Score: 2, MaxScore: 4, Waiting: 1}) {
		t.Errorf("second try = %+v", result)
	}
	if _, err := assessment.Mark(w.ctx, second, typed, 5, "teacher", ""); !errors.Is(err, assessment.ErrNoAnswer) {
		t.Errorf("more points than the question is worth: %v", err)
	}
	result = must[assessment.Result](t)(assessment.Mark(w.ctx, second, typed, 1.5, "teacher", "Hampir tepat"))
	if result != (assessment.Result{Score: 3.5, MaxScore: 4}) {
		t.Errorf("after marking = %+v", result)
	}

	results := must[[]queries.ListResultsRow](t)(w.q.ListResults(w.ctx, w.learner))
	if len(results) != 1 || results[0].Attempts != 2 || results[0].BestPercent != 87.5 || !results[0].Passed {
		t.Errorf("results = %+v", results)
	}

	other := question(assessment.TrueFalse, "Soalan kuiz lain")
	w.refused("an answer to a question the quiz does not ask", func(ctx context.Context, q *queries.Queries) error {
		return q.SaveAnswer(ctx, queries.SaveAnswerParams{AttemptID: second, QuizID: quiz, QuestionID: other, Response: json.RawMessage(`{}`)})
	})

	// The same question serves a listening exercise.
	track := id(w.q.CreateTrack(w.ctx, queries.CreateTrackParams{AudioID: w.asset(), LanguageCode: "ar", Title: "Di perpustakaan"}))
	exercise := id(w.q.CreateListeningExercise(w.ctx, queries.CreateListeningExerciseParams{TrackID: track, Title: "Faham"}))
	w.ok(w.q.PlaceListeningQuestion(w.ctx, queries.PlaceListeningQuestionParams{ExerciseID: exercise, QuestionID: choice}))
	if asked := must[[]queries.ListListeningQuestionsRow](t)(w.q.ListListeningQuestions(w.ctx, exercise)); len(asked) != 1 {
		t.Errorf("listening questions = %+v", asked)
	}
	for _, step := range []queries.SaveListeningProgressParams{
		{UserID: w.learner, TrackID: track, PositionMs: 9000, Completed: true},
		{UserID: w.learner, TrackID: track, PositionMs: 100},
	} {
		w.ok(w.q.SaveListeningProgress(w.ctx, step))
	}
	heard := must[queries.ListeningProgress](t)(w.q.GetListeningProgress(w.ctx, queries.GetListeningProgressParams{UserID: w.learner, TrackID: track}))
	if heard.PositionMs != 100 || !heard.CompletedAt.Valid {
		t.Errorf("replaying forgets that it was finished: %+v", heard)
	}
}

func TestProgressIsKeptApartFromContent(t *testing.T) {
	w := newWorld(t)
	id := must[int64](t)
	lesson := id(w.q.CreateLesson(w.ctx, queries.CreateLessonParams{Slug: "numbers", TargetLanguageCode: "ar", Status: "published"}))

	for _, percent := range []int16{60, 100, 20} {
		w.ok(w.q.SaveLessonProgress(w.ctx, queries.SaveLessonProgressParams{UserID: w.learner, LessonID: lesson, Percent: percent}))
	}
	done := must[queries.ProgressLessonProgress](t)(w.q.GetLessonProgress(w.ctx, queries.GetLessonProgressParams{UserID: w.learner, LessonID: lesson}))
	if done.Percent != 100 || !done.CompletedAt.Valid {
		t.Errorf("progress went backwards: %+v", done)
	}

	now := time.Date(2026, 12, 14, 8, 0, 0, 0, time.FixedZone("MYT", 8*60*60))
	for _, at := range []time.Time{now.AddDate(0, 0, -1), now, now} {
		w.ok(progress.Record(w.ctx, w.learner, progress.Activity{Kind: "lesson", Subject: lesson, Points: 10, Seconds: 60, At: at}))
	}
	if streak := must[int](t)(progress.Streak(w.ctx, w.learner, now)); streak != 2 {
		t.Errorf("streak = %d", streak)
	}

	for review, want := range []int{1, 6} {
		due := must[time.Time](t)(progress.Review(w.ctx, w.learner, 1, 5, now))
		if want := time.Date(2026, 12, 14+want, 0, 0, 0, 0, time.UTC); !due.Equal(want) {
			t.Errorf("review %d is due %v, want %v", review+1, due, want)
		}
	}

	achievement := id(w.q.CreateAchievement(w.ctx, queries.CreateAchievementParams{Code: "first-lesson", Points: 5}))
	for _, want := range []int64{1, 0} {
		awarded := must[int64](t)(w.q.AwardAchievement(w.ctx, queries.AwardAchievementParams{UserID: w.learner, AchievementID: achievement}))
		if awarded != want {
			t.Errorf("awarded %d times, want %d", awarded, want)
		}
	}
	id(w.q.CreateStudyPlan(w.ctx, queries.CreateStudyPlanParams{UserID: w.learner, DailyMinutes: 15}))
	w.refused("a second active study plan", func(ctx context.Context, q *queries.Queries) error {
		_, err := q.CreateStudyPlan(ctx, queries.CreateStudyPlanParams{UserID: w.learner, DailyMinutes: 30})
		return err
	})
}

func TestSpeakingWritingAndTutor(t *testing.T) {
	client := open(t)
	w := world{t: t, ctx: client.Context(), q: repository.Queries(client.Context()), learner: account(client, models.Learner)}
	other, checker := account(client, models.Learner), account(client, models.Learner)
	id := must[int64](t)

	speaking := id(w.q.CreateSpeakingExercise(w.ctx, queries.CreateSpeakingExerciseParams{Kind: "pronunciation", LanguageCode: "ar", Prompt: "Sebut", ExpectedText: "كِتَاب", EntryID: repository.ID(1)}))
	recording := id(w.q.CreateRecording(w.ctx, queries.CreateRecordingParams{UserID: w.learner, AudioID: w.asset()}))
	w.refused("someone else's recording", func(ctx context.Context, q *queries.Queries) error {
		_, err := q.CreateSpeakingAttempt(ctx, queries.CreateSpeakingAttemptParams{ExerciseID: speaking, UserID: other, RecordingID: recording})
		return err
	})
	attempt := id(w.q.CreateSpeakingAttempt(w.ctx, queries.CreateSpeakingAttemptParams{ExerciseID: speaking, UserID: w.learner, RecordingID: recording}))
	evaluation := id(w.q.CreateSpeakingEvaluation(w.ctx, queries.CreateSpeakingEvaluationParams{AttemptID: attempt, Source: "ai", Overall: 80}))

	history := func() queries.ListSpeakingHistoryRow {
		return must[[]queries.ListSpeakingHistoryRow](t)(w.q.ListSpeakingHistory(w.ctx, queries.ListSpeakingHistoryParams{UserID: w.learner, ExerciseID: speaking}))[0]
	}
	if history().VerifiedBy.Valid {
		t.Error("an AI judgement starts out verified")
	}
	id(w.q.VerifySpeakingEvaluation(w.ctx, queries.VerifySpeakingEvaluationParams{ID: evaluation, VerifiedBy: repository.ID(checker)}))
	if history().VerifiedBy.Int64 != checker {
		t.Error("the checker's confirmation is not kept")
	}

	writing := id(w.q.CreateWritingExercise(w.ctx, queries.CreateWritingExerciseParams{LanguageCode: "ar", Prompt: "Tulis tentang rumahmu"}))
	var last queries.SubmitWritingRow
	for range 2 {
		last = must[queries.SubmitWritingRow](t)(w.q.SubmitWriting(w.ctx, queries.SubmitWritingParams{ExerciseID: writing, UserID: w.learner, Body: "بَيْتِي كَبِيرٌ"}))
	}
	if last.Version != 2 {
		t.Errorf("version = %d", last.Version)
	}
	w.ok(w.q.AddWritingCorrection(w.ctx, queries.AddWritingCorrectionParams{SubmissionID: last.ID, Source: "teacher", EndAt: 5, Replacement: "بَيْتُنَا"}))
	id(w.q.CreateWritingEvaluation(w.ctx, queries.CreateWritingEvaluationParams{SubmissionID: last.ID, Source: "teacher", Score: 90}))

	session := id(w.q.CreateTutorSession(w.ctx, queries.CreateTutorSessionParams{UserID: w.learner, TargetLanguageCode: "ar", ExplanationLanguageCode: "ms"}))
	for _, role := range []string{"learner", "tutor"} {
		message := must[queries.AddTutorMessageRow](t)(w.q.AddTutorMessage(w.ctx, queries.AddTutorMessageParams{SessionID: session, Role: role, Content: "…"}))
		if role == "tutor" {
			w.ok(w.q.AddMessageReference(w.ctx, queries.AddMessageReferenceParams{MessageID: message.ID, EntryID: repository.ID(1)}))
			w.ok(w.q.SaveTutorFeedback(w.ctx, queries.SaveTutorFeedbackParams{MessageID: message.ID, UserID: w.learner, Helpful: true}))
		}
	}
	if messages := must[[]queries.TutoringMessage](t)(w.q.ListTutorMessages(w.ctx, session)); len(messages) != 2 || messages[1].Position != 1 {
		t.Errorf("messages = %+v", messages)
	}
}

func TestLinguisticsAndReferences(t *testing.T) {
	w := newWorld(t)
	id := must[int64](t)

	sense := id(w.q.CreateSense(w.ctx, queries.CreateSenseParams{EntryID: 1}))
	w.ok(w.q.CreateDefinition(w.ctx, queries.CreateDefinitionParams{SenseID: sense, LanguageCode: "ar", Text: "تعريف"}))
	id(w.q.CreatePronunciation(w.ctx, queries.CreatePronunciationParams{EntryID: 1, DialectCode: "ar", SystemCode: repository.Text("din-31635"), Transliteration: repository.Text("kitāb")}))
	w.ok(w.q.SetEtymology(w.ctx, queries.SetEtymologyParams{EntryID: 1, LanguageCode: "ms", Text: "Daripada akar ك ت ب"}))
	w.refused("a translation matched to a sense of another word", func(ctx context.Context, _ *queries.Queries) error {
		_, err := db.Exec(ctx, "update translation.translations set sense_id = $1 where entry_id = 2", sense)
		return err
	})

	w.ok(w.q.SetConjugation(w.ctx, queries.SetConjugationParams{EntryID: 2, Tense: "past", Voice: "active", Mood: "none", Person: 3, Gender: "m", Number: "singular", Text: "أَرْسَلَ"}))
	if forms := must[[]queries.MorphologyConjugation](t)(w.q.ListConjugations(w.ctx, 2)); len(forms) != 1 {
		t.Errorf("conjugations = %+v", forms)
	}
	pattern := id(w.q.CreatePattern(w.ctx, queries.CreatePatternParams{Pattern: "أَفْعَلَ", Kind: "verb", VerbForm: sql.NullInt16{Int16: 4, Valid: true}}))
	w.ok(w.q.SetEntryPattern(w.ctx, queries.SetEntryPatternParams{EntryID: 2, PatternID: repository.ID(pattern)}))

	topic := id(w.q.CreateTopic(w.ctx, queries.CreateTopicParams{Discipline: "nahwu", Code: "fail", TitleAr: "الفاعل"}))
	rule := id(w.q.CreateRule(w.ctx, queries.CreateRuleParams{TopicID: topic, LanguageCode: "ms", Title: "Fa'il", Body: "Sentiasa marfu'."}))
	w.ok(w.q.LinkEntryRule(w.ctx, queries.LinkEntryRuleParams{EntryID: 1, RuleID: rule}))
	analysis := id(w.q.CreateAnalysis(w.ctx, "جَاءَ الطَّالِبُ"))
	w.ok(w.q.AddAnalysisToken(w.ctx, queries.AddAnalysisTokenParams{AnalysisID: analysis, Token: "الطَّالِبُ", Irab: "فاعل مرفوع", RuleID: repository.ID(rule)}))

	// A synonym is stored once and found from both words.
	w.ok(w.q.CreateRelation(w.ctx, queries.CreateRelationParams{FromEntryID: 1, ToEntryID: 2, TypeCode: "synonym"}))
	if related := must[[]queries.ListRelationsRow](t)(w.q.ListRelations(w.ctx, 2)); len(related) != 1 || related[0].OtherID != 1 {
		t.Errorf("relations = %+v", related)
	}

	source := id(w.q.CreateSource(w.ctx, queries.CreateSourceParams{Kind: "dictionary", Title: "المعجم الوسيط"}))
	w.ok(w.q.CreateCitation(w.ctx, queries.CreateCitationParams{SourceID: source, EntryID: repository.ID(1), Locator: "m/s 775"}))
	if cited := must[[]queries.ListCitationsRow](t)(w.q.ListCitations(w.ctx, repository.ID(1))); len(cited) != 1 {
		t.Errorf("citations = %+v", cited)
	}
	contributor := id(w.q.CreateContributor(w.ctx, queries.CreateContributorParams{Name: "Cikgu"}))
	w.ok(w.q.AddEntryContributor(w.ctx, queries.AddEntryContributorParams{EntryID: 1, ContributorID: contributor, Role: "reviewer"}))

	model := id(w.q.CreateEmbeddingModel(w.ctx, queries.CreateEmbeddingModelParams{Provider: "test", Name: "tiny", Dimensions: 3}))
	for entry, vector := range map[int64]string{1: "[1,0,0]", 2: "[0,1,0]"} {
		w.ok(w.q.SetEmbedding(w.ctx, queries.SetEmbeddingParams{ModelID: model, EntryID: entry, Content: "x", ContentHash: "x", Embedding: json.RawMessage(vector)}))
	}
	nearest := must[[]queries.NearestEntriesRow](t)(w.q.NearestEntries(w.ctx, queries.NearestEntriesParams{ModelID: model, Embedding: json.RawMessage("[0.9,0.1,0]"), Most: 1}))
	if len(nearest) != 1 || nearest[0].EntryID != 1 {
		t.Errorf("nearest = %+v", nearest)
	}
	w.refused("an embedding of the wrong size", func(ctx context.Context, q *queries.Queries) error {
		return q.SetEmbedding(ctx, queries.SetEmbeddingParams{ModelID: model, EntryID: 3, Content: "x", ContentHash: "x", Embedding: json.RawMessage("[1]")})
	})
}

func TestSearchInTheDatabase(t *testing.T) {
	w := newWorld(t)

	for language, query := range map[string]string{"ms": "kitab", "en": "BOOK", "ar": "كِتَاب"} {
		found := must[[]queries.SearchEntriesRow](t)(w.q.SearchEntries(w.ctx, queries.SearchEntriesParams{Query: query, Language: language, Most: 5}))
		if len(found) == 0 || found[0].Tier != 0 {
			t.Errorf("%s %q: %+v", language, query, found)
		}
	}
	if found := must[[]queries.SearchEntriesRow](t)(w.q.SearchEntries(w.ctx, queries.SearchEntriesParams{Query: "100%_", Language: "ms", Most: 5})); len(found) != 0 {
		t.Errorf("wildcards are taken literally: %+v", found)
	}

	// The database folds text exactly as the application does.
	rows, err := db.From(w.ctx).QueryContext(w.ctx, "select language_code, text, normalized from search.terms")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	checked := 0
	for rows.Next() {
		var language, text, normalized string
		w.ok(rows.Scan(&language, &text, &normalized))
		fold := dictionary.NormalizeLatin
		if language == "ar" {
			fold = dictionary.NormalizeArabic
		}
		if want := fold(text); want != normalized {
			t.Fatalf("%q folds to %q in the database and %q here", text, normalized, want)
		}
		checked++
	}
	w.ok(rows.Err())
	if checked < 1000 {
		t.Errorf("only %d terms checked", checked)
	}
}

func TestLearnersSeeNoAdminPages(t *testing.T) {
	client := open(t)
	learner := staff(client, models.Learner)

	want(t, 403, learner.Get("/admin").Status, "")
	want(t, 403, learner.Get("/admin/reports").Status, "")
	post(t, learner, "/admin/entries/1/revision", correction("x"), 403)
}
