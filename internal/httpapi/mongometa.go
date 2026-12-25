package httpapi

import (
	"context"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var mongoCollectionOptions = map[string]bool{
	"capped": true, "size": true, "max": true, "validator": true,
	"validationLevel": true, "validationAction": true, "collation": true,
	"timeseries": true, "clusteredIndex": true, "expireAfterSeconds": true,
	"viewOn": true, "pipeline": true,
}

var mongoTimeseriesOptions = map[string]bool{
	"timeField": true, "metaField": true, "granularity": true,
	"bucketMaxSpanSeconds": true, "bucketRoundingSeconds": true,
}

var mongoIndexOptions = map[string]bool{
	"name": true, "key": true, "unique": true, "sparse": true,
	"expireAfterSeconds": true, "partialFilterExpression": true,
	"collation": true, "hidden": true, "weights": true,
	"default_language": true, "language_override": true,
	"textIndexVersion": true, "2dsphereIndexVersion": true,
	"bits": true, "min": true, "max": true, "wildcardProjection": true,
}

func mongoMeta(ctx context.Context, db *mongo.Database, name string) (bson.Raw, bool, error) {
	cur, e := db.ListCollections(ctx, bson.M{"name": name})
	if e != nil {
		return nil, false, e
	}
	defer cur.Close(ctx)
	var info struct {
		Type    string `bson:"type"`
		Options bson.D `bson:"options"`
	}
	if !cur.Next(ctx) || cur.Decode(&info) != nil {
		return nil, false, os.ErrInvalid
	}
	if info.Type != "collection" && info.Type != "timeseries" && info.Type != "view" {
		return nil, false, os.ErrInvalid
	}
	opts := bson.D{}
	for _, v := range info.Options {
		if !mongoCollectionOptions[v.Key] {
			return nil, false, os.ErrInvalid
		}
		opts = append(opts, v)
	}
	if info.Type == "view" {
		raw, e := bson.Marshal(bson.D{{Key: "options", Value: opts}, {Key: "indexes", Value: bson.A{}}})
		if e != nil {
			return nil, false, e
		}
		if _, e = parseMongoMeta(raw); e != nil {
			return nil, false, e
		}
		return raw, true, nil
	}
	icur, e := db.Collection(name).Indexes().List(ctx)
	if e != nil {
		return nil, false, e
	}
	defer icur.Close(ctx)
	indexes := bson.A{}
	for icur.Next(ctx) {
		var idx bson.D
		if icur.Decode(&idx) != nil {
			return nil, false, os.ErrInvalid
		}
		keep := bson.D{}
		skip := false
		for _, v := range idx {
			if v.Key == "name" && v.Value == "_id_" {
				skip = true
			}
			if v.Key == "clustered" {
				if b, ok := v.Value.(bool); !ok || !b {
					return nil, false, os.ErrInvalid
				}
				skip = true
				continue
			}
			if v.Key == "v" || v.Key == "ns" {
				continue
			}
			if !mongoIndexOptions[v.Key] {
				return nil, false, os.ErrInvalid
			}
			keep = append(keep, v)
		}
		if !skip {
			indexes = append(indexes, keep)
		}
	}
	if icur.Err() != nil {
		return nil, false, icur.Err()
	}
	raw, e := bson.Marshal(bson.D{{Key: "options", Value: opts}, {Key: "indexes", Value: indexes}})
	if e != nil {
		return nil, false, e
	}
	if _, e = parseMongoMeta(raw); e != nil {
		return nil, false, e
	}
	return raw, false, nil
}

type mongoRestoreMeta struct {
	create  *options.CreateCollectionOptionsBuilder
	indexes []mongo.IndexModel
	view    bool
	viewOn  string
	viewCmd bson.D
}

func parseMongoMeta(raw bson.Raw) (mongoRestoreMeta, error) {
	var out mongoRestoreMeta
	if len(raw) == 0 || len(raw) > 1<<20 || raw.Validate() != nil {
		return out, os.ErrInvalid
	}
	var doc struct {
		Options bson.D   `bson:"options"`
		Indexes []bson.D `bson:"indexes"`
	}
	var all bson.D
	if bson.Unmarshal(raw, &all) != nil || bson.Unmarshal(raw, &doc) != nil {
		return out, os.ErrInvalid
	}
	for _, v := range all {
		if v.Key != "options" && v.Key != "indexes" {
			return out, os.ErrInvalid
		}
	}
	create := options.CreateCollection()
	seenOpt := map[string]bool{}
	var pipeline bson.A
	var collation any
	timed := false
	for _, v := range doc.Options {
		if !mongoCollectionOptions[v.Key] || seenOpt[v.Key] {
			return out, os.ErrInvalid
		}
		seenOpt[v.Key] = true
		switch v.Key {
		case "capped":
			b, ok := v.Value.(bool)
			if !ok {
				return out, os.ErrInvalid
			}
			create.SetCapped(b)
		case "size", "max":
			n, ok := mongoInt64(v.Value)
			if !ok || n < 0 {
				return out, os.ErrInvalid
			}
			if v.Key == "size" {
				create.SetSizeInBytes(n)
			} else {
				create.SetMaxDocuments(n)
			}
		case "validator":
			create.SetValidator(v.Value)
		case "validationLevel":
			s, ok := v.Value.(string)
			if !ok {
				return out, os.ErrInvalid
			}
			create.SetValidationLevel(s)
		case "validationAction":
			s, ok := v.Value.(string)
			if !ok {
				return out, os.ErrInvalid
			}
			create.SetValidationAction(s)
		case "collation":
			col, e := mongoCollation(v.Value)
			if e != nil {
				return out, e
			}
			collation = v.Value
			create.SetCollation(col)
		case "viewOn":
			s, ok := v.Value.(string)
			if !ok || !safeName.MatchString(s) {
				return out, os.ErrInvalid
			}
			out.view = true
			out.viewOn = s
		case "pipeline":
			a, ok := v.Value.(bson.A)
			if !ok {
				return out, os.ErrInvalid
			}
			for _, stage := range a {
				d, ok := stage.(bson.D)
				if !ok || len(d) == 0 {
					return out, os.ErrInvalid
				}
			}
			pipeline = a
		case "timeseries":
			ts, e := mongoTimeseries(v.Value)
			if e != nil {
				return out, e
			}
			timed = true
			create.SetTimeSeriesOptions(ts)
		case "clusteredIndex":
			doc, e := mongoClustered(v.Value)
			if e != nil {
				return out, e
			}
			timed = true
			create.SetClusteredIndex(doc)
		case "expireAfterSeconds":
			n, ok := mongoInt64(v.Value)
			if !ok || n <= 0 {
				return out, os.ErrInvalid
			}
			create.SetExpireAfterSeconds(n)
		}
	}
	if seenOpt["expireAfterSeconds"] && !timed {
		return out, os.ErrInvalid
	}
	if out.view || seenOpt["pipeline"] {
		if !out.view || !seenOpt["pipeline"] || len(doc.Indexes) != 0 {
			return out, os.ErrInvalid
		}
		for key := range seenOpt {
			if key != "viewOn" && key != "pipeline" && key != "collation" {
				return out, os.ErrInvalid
			}
		}
		out.viewCmd = bson.D{{Key: "viewOn", Value: out.viewOn}, {Key: "pipeline", Value: pipeline}}
		if collation != nil {
			out.viewCmd = append(out.viewCmd, bson.E{Key: "collation", Value: collation})
		}
		return out, nil
	}
	out.create = create
	seen := map[string]bool{}
	for _, idx := range doc.Indexes {
		model, name, e := mongoIndexModel(idx)
		if e != nil || name == "" || name == "_id_" || seen[name] {
			return out, os.ErrInvalid
		}
		seen[name] = true
		out.indexes = append(out.indexes, model)
	}
	return out, nil
}

func mongoTimeseries(v any) (*options.TimeSeriesOptionsBuilder, error) {
	doc, ok := v.(bson.D)
	if !ok || len(doc) == 0 {
		return nil, os.ErrInvalid
	}
	ts := options.TimeSeries()
	seen := map[string]bool{}
	for _, e := range doc {
		if !mongoTimeseriesOptions[e.Key] || seen[e.Key] {
			return nil, os.ErrInvalid
		}
		seen[e.Key] = true
		switch e.Key {
		case "timeField", "metaField", "granularity":
			s, ok := e.Value.(string)
			if !ok || s == "" {
				return nil, os.ErrInvalid
			}
			switch e.Key {
			case "timeField":
				ts.SetTimeField(s)
			case "metaField":
				ts.SetMetaField(s)
			case "granularity":
				if s != "seconds" && s != "minutes" && s != "hours" {
					return nil, os.ErrInvalid
				}
				ts.SetGranularity(s)
			}
		case "bucketMaxSpanSeconds", "bucketRoundingSeconds":
			n, ok := mongoInt64(e.Value)
			if !ok || n <= 0 {
				return nil, os.ErrInvalid
			}
			if e.Key == "bucketMaxSpanSeconds" {
				ts.SetBucketMaxSpan(time.Duration(n) * time.Second)
			} else {
				ts.SetBucketRounding(time.Duration(n) * time.Second)
			}
		}
	}
	if !seen["timeField"] {
		return nil, os.ErrInvalid
	}
	return ts, nil
}

func mongoClustered(v any) (bson.D, error) {
	doc, ok := v.(bson.D)
	if !ok || len(doc) == 0 {
		return nil, os.ErrInvalid
	}
	seen := map[string]bool{}
	for _, e := range doc {
		if seen[e.Key] {
			return nil, os.ErrInvalid
		}
		seen[e.Key] = true
		switch e.Key {
		case "v":
			if _, ok := mongoInt64(e.Value); !ok {
				return nil, os.ErrInvalid
			}
		case "key":
			key, ok := e.Value.(bson.D)
			if !ok || len(key) != 1 || key[0].Key != "_id" {
				return nil, os.ErrInvalid
			}
			if n, ok := mongoInt64(key[0].Value); !ok || n != 1 {
				return nil, os.ErrInvalid
			}
		case "name":
			if s, ok := e.Value.(string); !ok || s == "" {
				return nil, os.ErrInvalid
			}
		case "unique":
			if b, ok := e.Value.(bool); !ok || !b {
				return nil, os.ErrInvalid
			}
		default:
			return nil, os.ErrInvalid
		}
	}
	if !seen["key"] || !seen["unique"] {
		return nil, os.ErrInvalid
	}
	return doc, nil
}

func mongoInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		if n == float64(int64(n)) {
			return int64(n), true
		}
	}
	return 0, false
}

func mongoCollation(v any) (*options.Collation, error) {
	raw, e := bson.Marshal(v)
	if e != nil {
		return nil, os.ErrInvalid
	}
	var col options.Collation
	if bson.Unmarshal(raw, &col) != nil || col.Locale == "" {
		return nil, os.ErrInvalid
	}
	return &col, nil
}

func mongoIndexModel(idx bson.D) (mongo.IndexModel, string, error) {
	var model mongo.IndexModel
	opts := options.Index()
	name := ""
	for _, v := range idx {
		if !mongoIndexOptions[v.Key] {
			return model, "", os.ErrInvalid
		}
		switch v.Key {
		case "key":
			key, ok := v.Value.(bson.D)
			if !ok || len(key) == 0 {
				return model, "", os.ErrInvalid
			}
			model.Keys = key
		case "name":
			s, ok := v.Value.(string)
			if !ok {
				return model, "", os.ErrInvalid
			}
			name = s
			opts.SetName(s)
		case "unique", "sparse", "hidden":
			b, ok := v.Value.(bool)
			if !ok {
				return model, "", os.ErrInvalid
			}
			switch v.Key {
			case "unique":
				opts.SetUnique(b)
			case "sparse":
				opts.SetSparse(b)
			case "hidden":
				opts.SetHidden(b)
			}
		case "expireAfterSeconds", "textIndexVersion", "2dsphereIndexVersion", "bits":
			n, ok := mongoInt64(v.Value)
			if !ok {
				return model, "", os.ErrInvalid
			}
			switch v.Key {
			case "expireAfterSeconds":
				opts.SetExpireAfterSeconds(int32(n))
			case "textIndexVersion":
				opts.SetTextVersion(int32(n))
			case "2dsphereIndexVersion":
				opts.SetSphereVersion(int32(n))
			case "bits":
				opts.SetBits(int32(n))
			}
		case "min", "max":
			f, ok := v.Value.(float64)
			if !ok {
				if n, ok2 := mongoInt64(v.Value); ok2 {
					f, ok = float64(n), true
				}
			}
			if !ok {
				return model, "", os.ErrInvalid
			}
			if v.Key == "min" {
				opts.SetMin(f)
			} else {
				opts.SetMax(f)
			}
		case "partialFilterExpression":
			opts.SetPartialFilterExpression(v.Value)
		case "wildcardProjection":
			opts.SetWildcardProjection(v.Value)
		case "weights":
			opts.SetWeights(v.Value)
		case "default_language":
			s, ok := v.Value.(string)
			if !ok {
				return model, "", os.ErrInvalid
			}
			opts.SetDefaultLanguage(s)
		case "language_override":
			s, ok := v.Value.(string)
			if !ok {
				return model, "", os.ErrInvalid
			}
			opts.SetLanguageOverride(s)
		case "collation":
			col, e := mongoCollation(v.Value)
			if e != nil {
				return model, "", e
			}
			opts.SetCollation(col)
		}
	}
	if model.Keys == nil {
		return model, "", os.ErrInvalid
	}
	model.Options = opts
	return model, name, nil
}
