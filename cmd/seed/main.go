// Command seed imports the portfolio's current hardcoded data into MongoDB and
// copies its images into the uploads folder. Safe to re-run: non-empty
// collections are skipped and existing files are not overwritten.
//
//	go run ./cmd/seed [path-to-portfolio-public-dir]
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"go-backend/config"
	"go-backend/database"
)

var unsafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// importImage copies public/<rel> to uploads/<folder>-<clean name> and returns its URL.
func importImage(publicDir, uploadDir, rel string) string {
	rel = strings.TrimPrefix(rel, "/")
	src := filepath.Join(publicDir, filepath.FromSlash(rel))
	name := strings.Trim(unsafe.ReplaceAllString(strings.ReplaceAll(rel, "/", "-"), "-"), "-")
	dst := filepath.Join(uploadDir, name)
	if _, err := os.Stat(dst); err == nil {
		return "/uploads/" + name
	}
	in, err := os.Open(src)
	if err != nil {
		log.Printf("  ! missing image %s", src)
		return "/" + rel
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		log.Fatal(err)
	}
	return "/uploads/" + name
}

type project struct {
	Year, Title, Description, Image, Github, Demo string
	Tech                                          []string
}

func main() {
	cfg := config.Load()
	publicDir := filepath.Join("..", "Visnuka-Portfolio", "public")
	if len(os.Args) > 1 {
		publicDir = os.Args[1]
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatal(err)
	}
	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatalf("mongo: %v", err)
	}
	defer client.Disconnect(context.Background())
	db := client.Database(cfg.DBName)
	ctx := context.Background()

	seed := func(name string, docs []any) {
		n, _ := db.Collection(name).EstimatedDocumentCount(ctx)
		if n > 0 {
			log.Printf("%-13s skipped (already has %d documents)", name, n)
			return
		}
		if _, err := db.Collection(name).InsertMany(ctx, docs); err != nil {
			log.Fatal(err)
		}
		log.Printf("%-13s inserted %d documents", name, len(docs))
	}

	// projects
	ps := []project{
		{"Year 2", "Real Estate Agency", "Platform for viewing all property in Cambodia", "/other/realestatewebsite.png", "https://github.com/Sophavisnuka/real-estate-agency.git", "https://arch-daily-agency.vercel.app/", []string{"React.js", "PostgreSQL", "Tailwind"}},
		{"Year 2", "Automata Calculation", "A Simple website that let CADT Student in year2 can calculate and generate the image for automata course", "/other/automata.png", "https://github.com/Sophavisnuka/QuizDo.git", "https://automata-fawn.vercel.app/", []string{"React", "Tailwind"}},
		{"Year 2", "CADT Social Link", "A Website that list all social media of CSA(CADT Student Association).", "/other/cadt-social-link.png", "https://github.com/Sophavisnuka/CADT-Social-Link.git", "https://cadt-social-media.netlify.app/", []string{"React", "Tailwind"}},
		{"Year 2", "ACET Conference Management", "A website for researcher to submit research paper and managing Conferences", "/other/Acet.png", "https://github.com/Somawatey/ACET-Conference-Management-System.git", "", []string{"React", "Laravel", "Tailwind"}},
		{"Year 3", "Smean Mobile App", "A Mobile App that convert audio to text in Khmer or English", "/other/smean.png", "https://github.com/Sophavisnuka/Smean-Mobile-App.git", "https://sophavisnukakhun.vercel.app/project", []string{"Flutter"}},
	}
	var projDocs []any
	for i, p := range ps {
		d := bson.D{{Key: "order", Value: i + 1}, {Key: "year", Value: p.Year}, {Key: "title", Value: p.Title},
			{Key: "description", Value: p.Description}, {Key: "image", Value: importImage(publicDir, cfg.UploadDir, p.Image)},
			{Key: "technologies", Value: p.Tech}, {Key: "github", Value: p.Github}}
		if p.Demo != "" {
			d = append(d, bson.E{Key: "demo", Value: p.Demo})
		}
		projDocs = append(projDocs, d)
	}
	seed("projects", projDocs)

	// posters
	posters := []string{"1-day-see you tmr.jpg", "3-Day-Countdown.jpg", "7-day-Countdown.jpg", "Artboard 3.jpg", "Artboard5.jpg", "King-Father-3.jpg", "kny.jpg", "Oum-tuk3.jpg", "Peace-2.jpg", "Phjum-BenArtboard 3.jpg", "See you today copy 2.jpg", "see-you-tomorrow1.jpg"}
	var posterDocs []any
	for i, f := range posters {
		posterDocs = append(posterDocs, bson.D{{Key: "order", Value: i + 1},
			{Key: "title", Value: strings.TrimSuffix(f, filepath.Ext(f))},
			{Key: "image", Value: importImage(publicDir, cfg.UploadDir, "/posters/"+f)}})
	}
	seed("posters", posterDocs)

	// experience
	seed("experience", []any{
		bson.D{{Key: "order", Value: 1}, {Key: "role", Value: "Backend Developer Intern"}, {Key: "place", Value: "Maxx Creation Technology"}, {Key: "duration", Value: "Apr 20 - Jul 20"}, {Key: "description", Value: "Worked as a backend developer intern, building and maintaining server-side features, working with databases, and collaborating with a development team on real-world projects."}},
		bson.D{{Key: "order", Value: 2}, {Key: "role", Value: "Fullstack Developer Intern"}, {Key: "place", Value: "Smean"}, {Key: "duration", Value: "Sep - Dec"}, {Key: "description", Value: "Worked as a fullstack intern on the Smean mobile app, contributing to both frontend and backend features."}},
		bson.D{{Key: "order", Value: 3}, {Key: "role", Value: "Graphic Design & Motion Graphic"}, {Key: "place", Value: "Freelance"}, {Key: "duration", Value: "Ongoing"}, {Key: "description", Value: "Freelance work creating poster designs, social media graphics, and motion graphic videos for clients and events."}},
	})

	// achievements
	seed("achievements", []any{
		bson.D{{Key: "order", Value: 1}, {Key: "title", Value: "Next-Gen Engagement Program-Batch II"}, {Key: "description", Value: "Certificate for volunteer as a trainer that teach freshmen student in CADT"}, {Key: "date", Value: "September 2025"}, {Key: "category", Value: "Academic"}},
		bson.D{{Key: "order", Value: 2}, {Key: "title", Value: "CADT Freshman Coding Championship"}, {Key: "description", Value: "I have volunteered as a Graphic designer and program coordinate for CFCC in CADT to promote the event and other activities"}, {Key: "date", Value: "August 2025"}, {Key: "category", Value: "Academic"}},
		bson.D{{Key: "order", Value: 3}, {Key: "title", Value: "Java Basic"}, {Key: "description", Value: "Completed the short course of Java basic"}, {Key: "date", Value: "January 2025"}, {Key: "category", Value: "Open Source"}},
		bson.D{{Key: "order", Value: 4}, {Key: "title", Value: "Sangkran CADT"}, {Key: "description", Value: "Certificate of appreciation for volunteering in Sangkran CADT"}, {Key: "date", Value: "April 2025"}, {Key: "category", Value: "Open Source"}},
	})

	fmt.Println("done. images are in", cfg.UploadDir)
}
