package goexifgps

import (
	"log"
	"github.com/rwcarlsen/goexif/exif"
	)


func DecodeGPS(ExifData *exif.Exif) (string, error) {
	// (string,error)
	lat, long, err := ExifData.LatLong()
	//F, err := GetGPS(ExifData)

	if err != nil {
          log.Fatal(err)	
	}

	//Latitude := RefFormat(F.LatRef, F.Lat)
	//Longitude := RefFormat(F.LongRef, F.Long)
	//Location := MapFriendly(Latitude, Longitude)
	location := MapFriendly(lat, long)
	//return Location, nil
	return location, nil
}
