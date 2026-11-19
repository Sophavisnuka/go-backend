package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// parseID accepts an ObjectID hex string, otherwise treats the id as a plain string.
func parseID(s string) any {
	if oid, err := bson.ObjectIDFromHex(s); err == nil {
		return oid
	}
	return s
}

// readDoc parses the request body (extended JSON) into a bson.M.
func readDoc(c *gin.Context) (bson.M, error) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 5<<20))
	if err != nil {
		return nil, err
	}
	var doc bson.M
	if err := bson.UnmarshalExtJSON(raw, false, &doc); err != nil {
		return nil, errors.New("invalid JSON: " + err.Error())
	}
	return doc, nil
}

// collection validates the :name param and returns the collection.
func (s *Studio) collection(c *gin.Context) (*mongo.Collection, bool) {
	name := c.Param("name")
	if !validName(name) {
		fail(c, http.StatusBadRequest, errors.New("invalid collection name"))
		return nil, false
	}
	return s.DB.Collection(name), true
}

// buildFilter parses the optional ?filter= extended-JSON query. Server-side JS operators are refused.
func buildFilter(c *gin.Context) (bson.M, error) {
	filter := bson.M{}
	q := strings.TrimSpace(c.Query("filter"))
	if q == "" {
		return filter, nil
	}
	if strings.Contains(q, "$where") || strings.Contains(q, "$function") || strings.Contains(q, "$accumulator") {
		return nil, errors.New("server-side JavaScript operators are not allowed")
	}
	if err := bson.UnmarshalExtJSON([]byte(q), false, &filter); err != nil {
		return nil, errors.New("invalid filter JSON: " + err.Error())
	}
	return filter, nil
}

func (s *Studio) ListDocuments(c *gin.Context) {
	coll, ok := s.collection(c)
	if !ok {
		return
	}
	filter, err := buildFilter(c)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 25
	}
	sortField := c.DefaultQuery("sort", "_id")
	dir := 1
	if c.Query("order") == "desc" {
		dir = -1
	}

	ctx, cancel := timeout(c)
	defer cancel()
	total, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	cur, err := coll.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: sortField, Value: dir}}).
		SetSkip(int64((page-1)*limit)).
		SetLimit(int64(limit)))
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	var docs []bson.M
	if err := cur.All(ctx, &docs); err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	out := make([]json.RawMessage, 0, len(docs))
	for _, d := range docs {
		j, err := toJSON(d)
		if err != nil {
			fail(c, http.StatusInternalServerError, err)
			return
		}
		out = append(out, j)
	}
	c.JSON(http.StatusOK, gin.H{"documents": out, "total": total, "page": page, "limit": limit})
}

func (s *Studio) GetDocument(c *gin.Context) {
	coll, ok := s.collection(c)
	if !ok {
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	var doc bson.M
	if err := coll.FindOne(ctx, bson.M{"_id": parseID(c.Param("id"))}).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			fail(c, http.StatusNotFound, errors.New("document not found"))
			return
		}
		fail(c, http.StatusInternalServerError, err)
		return
	}
	j, _ := toJSON(doc)
	c.Data(http.StatusOK, "application/json", j)
}

func (s *Studio) CreateDocument(c *gin.Context) {
	coll, ok := s.collection(c)
	if !ok {
		return
	}
	doc, err := readDoc(c)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	res, err := coll.InsertOne(ctx, doc)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	id, _ := toJSON(bson.M{"_id": res.InsertedID})
	c.Data(http.StatusCreated, "application/json", id)
}

// UpdateDocument replaces the document body while keeping its _id.
func (s *Studio) UpdateDocument(c *gin.Context) {
	coll, ok := s.collection(c)
	if !ok {
		return
	}
	doc, err := readDoc(c)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	delete(doc, "_id")
	ctx, cancel := timeout(c)
	defer cancel()
	res, err := coll.ReplaceOne(ctx, bson.M{"_id": parseID(c.Param("id"))}, doc)
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	if res.MatchedCount == 0 {
		fail(c, http.StatusNotFound, errors.New("document not found"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"modified": res.ModifiedCount})
}

func (s *Studio) DeleteDocument(c *gin.Context) {
	coll, ok := s.collection(c)
	if !ok {
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	res, err := coll.DeleteOne(ctx, bson.M{"_id": parseID(c.Param("id"))})
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	if res.DeletedCount == 0 {
		fail(c, http.StatusNotFound, errors.New("document not found"))
		return
	}
	c.Status(http.StatusNoContent)
}
