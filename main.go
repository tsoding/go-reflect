package main

import (
	"fmt"
	"encoding/json"
	"io/ioutil"
	"reflect"
)

type Person struct {
	Name string `json:"name"`
	Age int `json:"age"`
}

type Message struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Joined struct {
	Type string `json:"type"`
	User string `json:"user"`
}

type Payload struct {
	Reason string `json:"reason"`
	Duration string `json:"duration"`
}

type Banned struct {
	Type string `json:"type"`
	Payload Payload `json:"payload"`
}

type ListOfThings struct {
	List []string `json:"list"`
}

func mapGenericToTyped(data any, v any) {
	mapGenericToTypedInternal(data, reflect.ValueOf(v))
}

func mapGenericToTypedInternal(data any, rv reflect.Value) {
	if rv.Kind() != reflect.Pointer {
		return
	}
	rv = rv.Elem()

	if rv.Kind() == reflect.Struct {
		dataObject, ok := data.(Object);
		if !ok {
			return
		}

		rt := rv.Type();
		for i := 0; i < rv.NumField(); i += 1 {
			fieldName := rt.Field(i).Tag.Get("json")
			dataValue, ok := dataObject[fieldName];
			if ok {
				mapGenericToTypedInternal(dataValue, rv.Field(i).Addr())
			}
		}

		return
	}

	if rv.Kind() == reflect.String {
		dataString, ok := data.(string)
		if !ok {
			return
		}
		rv.SetString(dataString)
		return
	}

	if rv.Kind() == reflect.Slice {
		dataSlice, ok := data.(Array)
		if !ok {
			return
		}
		for i := range dataSlice {
			elem := reflect.New(rv.Type().Elem());
			mapGenericToTypedInternal(dataSlice[i], elem)
			rv.Set(reflect.Append(rv, elem.Elem()))
		}
		return
	}

	panic(fmt.Sprintf("TODO: %v", rv.Kind()))
}

type Object = map[string]any
type Array = []interface{}

func main() {
	bytes, err := ioutil.ReadFile("message4.json");
	if err != nil {
		panic(err);
	}
	var ast any
	err = json.Unmarshal(bytes, &ast);
	if err != nil {
		panic(err)
	}

	typ := getTypeField(ast)

	fmt.Printf("%#v\n", ast);

	if typ == "Message" {
		var message Message
		mapGenericToTyped(ast, &message)
		fmt.Printf("message = %#v", message)
		return
	}
	if typ == "Joined" {
		var joined Joined
		mapGenericToTyped(ast, &joined)
		fmt.Printf("joined = %#v", joined)
		return
	}
	if typ == "Banned" {
		var banned Banned
		mapGenericToTyped(ast, &banned)
		fmt.Printf("banned = %#v", banned)
		return
	}
	if typ == "ListOfThings" {
		var listOfThings ListOfThings
		mapGenericToTyped(ast, &listOfThings)
		fmt.Printf("listOfThings = %#v", listOfThings)
		return
	}

	panic(fmt.Sprintf("Unknown message type \"%v\"", typ))
}

func getTypeField(a any) string {
	b, ok := a.(Object)
	if !ok {
		return ""
	}

	c, ok := b["type"];
	if !ok {
		return ""
	}

	d, ok := c.(string)
	if !ok {
		return ""
	}

	return d
}
