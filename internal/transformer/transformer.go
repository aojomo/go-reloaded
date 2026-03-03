package transformer

func Transformer(sentence string) string{

	result:= Hexadecimal(sentence)
	result = Binary(result)
	result = Up(result)
	result = Cap(result)
	result = Low(result)
	result = Punc(result)
	result = PuncQuote(result)
	result = Vowels(result)

	return  result 
}