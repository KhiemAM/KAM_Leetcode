/*
Example 1:

Input: queries = ["word","note","ants","wood"], dictionary = ["wood","joke","moat"]
Output: ["word","note","wood"]
Explanation:
- Changing the 'r' in "word" to 'o' allows it to equal the dictionary word "wood".
- Changing the 'n' to 'j' and the 't' to 'k' in "note" changes it to "joke".
- It would take more than 2 edits for "ants" to equal a dictionary word.
- "wood" can remain unchanged (0 edits) and match the corresponding dictionary word.
Thus, we return ["word","note","wood"].
Example 2:

Input: queries = ["yes"], dictionary = ["not"]
Output: []
Explanation:
Applying any two edits to "yes" cannot make it equal to "not". Thus, we return an empty array.

Constraints:

1 <= queries.length, dictionary.length <= 100
n == queries[i].length == dictionary[j].length
1 <= n <= 100
All queries[i] and dictionary[j] are composed of lowercase English letters.
*/

package main

func twoEditWords(queries []string, dictionary []string) []string {
	var result []string
	for _, query := range queries {
		for _, dic := range dictionary {
			count := 0
			for i := 0; i < len(query); i++ {
				if query[i] != dic[i] {
					count++
				}
			}

			if count <= 2 {
				result = append(result, query)
				break
			}
		}
	}
	return result
}

// func main() {
// 	queries := []string{"word", "note", "ants", "wood"}
// 	dictionary := []string{"wood", "joke", "moat"}
// 	result := twoEditWords(queries, dictionary)
// 	println(result) // Output: ["word", "note", "wood"]
// }
