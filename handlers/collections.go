package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cloudinary/cloudinary-go/v2"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Studio holds what every handler needs.
type Studio struct {
	DB        *mongo.Database
	UploadDir string
	Cloud     *cloudinary.Cloudinary // nil => store uploads on local disk
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func validName(n string) bool { return nameRe.MatchString(n) && !strings.HasPrefix(n, "system") }

func timeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 10*time.Second)
}

func fail(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"error": err.Error()})
}

// toJSON converts a BSON value to relaxed extended JSON (ObjectID -> {"$oid": ...}),
// which round-trips safely through the admin UI.
func toJSON(v any) (json.RawMessage, error) {
	b, err := bson.MarshalExtJSON(v, false, false)
	return json.RawMessage(b), err
}

// ---- collections -----------------------------------------------------------

func (s *Studio) ListCollections(c *gin.Context) {
	ctx, cancel := timeout(c)
	defer cancel()
	names, err := s.DB.ListCollectionNames(ctx, bson.D{})
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	sort.Strings(names)
	type item struct {
		Name  string `json:"name"`
		Count int64  `json:"count"`
	}
	out := make([]item, 0, len(names))
	for _, n := range names {
		if strings.HasPrefix(n, "system.") {
			continue
		}
		cnt, _ := s.DB.Collection(n).EstimatedDocumentCount(ctx)
		out = append(out, item{n, cnt})
	}
	c.JSON(http.StatusOK, gin.H{"database": s.DB.Name(), "collections": out})
}

func (s *Studio) CreateCollection(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || !validName(body.Name) {
		fail(c, http.StatusBadRequest, errors.New("name must be 1-64 chars: letters, digits, _ or -"))
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := s.DB.CreateCollection(ctx, body.Name); err != nil {
		fail(c, http.StatusConflict, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"name": body.Name})
}

func (s *Studio) DropCollection(c *gin.Context) {
	name := c.Param("name")
	if !validName(name) {
		fail(c, http.StatusBadRequest, errors.New("invalid collection name"))
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := s.DB.Collection(name).Drop(ctx); err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	c.Status(http.StatusNoContent)
}
