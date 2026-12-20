// Command translations keeps internal/locale/translations up to date with the website's texts: it removes
// the ones that nothing uses anymore, and has Claude translate the ones that have no translation yet.
// Translations that are there stay as they are, so it's fine to correct them by hand.
//
// Run it after changing texts, or after adding a language to locale.Languages:
//
//	go run ./scripts/translations
//
// It needs Claude Code (https://claude.com/claude-code), logged in.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/osuAkatsuki/hanayo/internal/locale"
)

const (
	model = "claude-opus-5-5"
	// Claude gets at most this many texts at once, and each of them at most this many times.
	textsPerCall = 100
	attempts     = 3
	callTimeout  = 10 * time.Minute

	languagesAtOnce = 8
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	f, err := find()
	if err != nil {
		return err
	}
	if len(f.problems) > 0 {
		return errors.New(strings.Join(f.problems, "\n"))
	}

	results := make([]error, len(locale.Languages))
	slots := make(chan struct{}, languagesAtOnce)
	var running sync.WaitGroup
	for i, language := range locale.Languages {
		if language.Code == locale.Default {
			continue
		}
		running.Add(1)
		go func(i int, language locale.Language) {
			defer running.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if err := update(ctx, language, f); err != nil {
				results[i] = fmt.Errorf("%s: %w", language.Code, err)
			}
		}(i, language)
	}
	running.Wait()
	return errors.Join(results...)
}

// update brings the file of a language up to date.
func update(ctx context.Context, language locale.Language, f *found) error {
	catalog, err := readCatalog(language.Code)
	if err != nil {
		return err
	}
	translations := map[string]string{}
	var missing texts
	var broken []error
	for _, text := range append(append(texts{}, f.pages...), f.scripts...) {
		translated := catalog.Pages[text.Text]
		if translated == "" {
			translated = catalog.Scripts[text.Text]
		}
		if translated == "" {
			missing = append(missing, text)
			continue
		}
		translations[text.Text] = translated
		if err := check(text.Text, translated); err != nil {
			broken = append(broken, fmt.Errorf("correct the translation of %q, or delete it to have it translated again: %w", text.Text, err))
		}
	}

	for len(missing) > 0 {
		batch := missing[:min(textsPerCall, len(missing))]
		missing = missing[len(batch):]
		if err := translate(ctx, language, batch, translations); err != nil {
			return errors.Join(err, writeCatalog(language.Code, f, translations))
		}
		if err := writeCatalog(language.Code, f, translations); err != nil {
			return err
		}
		fmt.Printf("%s: translated %d texts, %d left\n", language.Code, len(batch), len(missing))
	}
	return errors.Join(append(broken, writeCatalog(language.Code, f, translations))...)
}

func catalogPath(code string) string {
	return "internal/locale/translations/" + code + ".json"
}

func readCatalog(code string) (locale.Catalog, error) {
	var catalog locale.Catalog
	data, err := os.ReadFile(catalogPath(code))
	if errors.Is(err, fs.ErrNotExist) {
		return catalog, nil
	}
	if err != nil {
		return catalog, err
	}
	return catalog, json.Unmarshal(data, &catalog)
}

func writeCatalog(code string, f *found, translations map[string]string) error {
	pick := func(wanted texts) map[string]string {
		picked := map[string]string{}
		for _, text := range wanted {
			if translated := translations[text.Text]; translated != "" {
				picked[text.Text] = translated
			}
		}
		return picked
	}
	var file bytes.Buffer
	encoder := json.NewEncoder(&file)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(locale.Catalog{Pages: pick(f.pages), Scripts: pick(f.scripts)}); err != nil {
		return err
	}
	return os.WriteFile(catalogPath(code), file.Bytes(), 0o644)
}

const instructions = `You translate the website of Akatsuki, a private server for the rhythm game osu!, for players who speak the language you are given.

- Write what a fluent player would write: natural, short and friendly, with the informal form of address if the language has one. Never translate word by word.
- Use the words that osu! players of that language use. Keep the English ones that they keep, such as beatmap, pp, combo, replay or the names of mods and ranks.
- Keep names: Akatsuki, osu!, Discord, Iteki, Bancho, Vanilla, Relax, Autopilot, and what is in <code>.
- A text can be a button, a heading or a label, so keep it about as short as the English one. The files that use it tell you where it is.
- Keep every HTML tag with its attributes, every link and every placeholder exactly as they are. Placeholders are %s, %d, %v and {{ name }} or {{- name }}. If %s and the like have to change their order, number them: %[2]s is the second value of the English text.
- Any number can take the place of a placeholder, so choose words that fit all of them.
- You also get the translations that are already there. Use the same words and the same form of address.

What some texts mean:
- "%s set %s": a player (first) set a score worth much pp on a map (second). "claimed #1 on": took the first place of the map's leaderboard.
- "First Places" and "High PP": tabs with such scores.
- "Length" and "%s drain": how long a map is, with and without its breaks. "Passes/Plays": how often it was passed and played.
- "Mutual": two players are each other's friends. "Unmutual": a button to stop being friends with someone who is your friend too.
- "Closed", "Open" and "Invite Only": whether players can join a clan. "Kick": a button that removes a member.
- "Get": a link that downloads a replay. "Achieved": when a score was set. "Points": the score. "Ranked?": whether it counts for the player's ranking.
- "silenced": can't chat for a while. "restricted": hidden from others. "locked" and "banned": can't log in.
- Texts that start with a space or a dash follow a link.

Answer with one translation for each text, in the same order.`

const answerSchema = `{"type":"object","properties":{"translations":{"type":"array","items":{"type":"string"}}},"required":["translations"],"additionalProperties":false}`

// translate adds the translations of batch to translations.
func translate(ctx context.Context, language locale.Language, batch texts, translations map[string]string) error {
	var mistakes []string
	for attempt := 1; attempt <= attempts; attempt++ {
		question, err := json.Marshal(map[string]interface{}{
			"language":                      fmt.Sprintf("%s (%s)", language.Name, language.Code),
			"existing_translations":         translations,
			"mistakes_in_your_last_attempt": mistakes,
			"texts":                         batch,
		})
		if err != nil {
			return err
		}
		answers, err := ask(ctx, question)
		if err != nil {
			return err
		}
		if len(answers) != len(batch) {
			mistakes = []string{fmt.Sprintf("there were %d texts, but %d translations", len(batch), len(answers))}
			continue
		}
		mistakes = nil
		var again texts
		for i, text := range batch {
			if err := check(text.Text, answers[i]); err != nil {
				mistakes = append(mistakes, fmt.Sprintf("%q as %q: %s", text.Text, answers[i], err))
				again = append(again, text)
				continue
			}
			translations[text.Text] = answers[i]
		}
		if len(again) == 0 {
			return nil
		}
		batch = again
	}
	return fmt.Errorf("no usable translation after %d attempts:\n%s", attempts, strings.Join(mistakes, "\n"))
}

func ask(ctx context.Context, question []byte) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "claude", "--print",
		"--model", model,
		"--system-prompt", instructions,
		"--json-schema", answerSchema,
		"--output-format", "json",
		"--tools", "",
		"--setting-sources", "",
		"--strict-mcp-config",
		"--no-session-persistence",
	)
	command.Stdin = bytes.NewReader(question)
	output, err := command.Output()
	var answer struct {
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		Output  struct {
			Translations []string `json:"translations"`
		} `json:"structured_output"`
	}
	if parseErr := json.Unmarshal(output, &answer); parseErr != nil {
		return nil, fmt.Errorf("claude: %w", errors.Join(err, parseErr))
	}
	if err != nil || answer.IsError {
		return nil, fmt.Errorf("claude: %s", answer.Result)
	}
	return answer.Output.Translations, nil
}
