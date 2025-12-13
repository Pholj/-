from stats import *
import sys

def main():
    if len(sys.argv) != 2:
        print("Usage: python3 main.py <path_to_book>")
        sys.exit(1)

    file_location = sys.argv[1]
    file = get_book_text(file_location)
    char_count = get_char_count(file)
    char_stats = sort_dict(char_count)
    print("============ BOOKBOT ============")
    print(f"Analyzing book found at {file_location}")
    print("----------- Word Count ----------")
    print(f"Found {get_word_count(file)} total words")
    print("--------- Character Count -------")
    for charac in char_stats:
        #charac is {'char': ' ', 'num': 70480}
        if charac["char"].isalpha():
            print(f"{charac['char']}: {charac['num']}")
    print("============= END ===============")

main()