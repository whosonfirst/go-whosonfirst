package fetch

// WHOSONFIRST_DATA_READER_URI is a go-reader "findingaid" URI that resolves records using the data.whosonfirst.org findingaid
// and reads them from the corresponding whosonfirst-data repository on raw.githubusercontent.com.
const WHOSONFIRST_DATA_READER_URI string = "findingaid://https/data.whosonfirst.org/findingaid?template=https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/"
