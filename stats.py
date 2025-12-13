def get_book_text(filepath):
    with open(filepath) as f:
        file_contents = f.read()
    return file_contents

def get_word_count(file):
    return len(file.split())


def get_char_count(file):
    char_dict = {}
    for cha in file:
        cha = cha.lower()
        if cha not in char_dict:
            char_dict[cha] = 1
        else:
            char_dict[cha] += 1
    return char_dict

def sort_dict(dictionary):
    new_dict = []
    for key in dictionary:
        new_dict.append({"char":key, "num": dictionary[key]})
    new_dict = sorted(new_dict, key=lambda item: item["num"], reverse=True)
    return new_dict