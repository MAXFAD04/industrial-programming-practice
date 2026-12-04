package stringsx

// Clip returns at most max BYTES, not runes. It may split UTF-8.
// Negative max is treated as zero, matching the tutorial contract.
func Clip(s string,max int)string{
    if max<0{max=0}
    if len(s)<=max{return s}
    return s[:max]
}
