package main

/*
mkdir -p concurrent-test
touch "concurrent-test/1.txt"
touch "concurrent-test/some space.txt"

concurrent -cmd="echo 1"
concurrent -cmd="echo {}"
concurrent -cmd="echo {}" 1
concurrent -cmd="echo {}" 1 2
concurrent -cmd="echo {} {}" 1 2
concurrent -cmd="echo {} {}" 1 2 3

concurrent -cmd="echo 1" -i # 무한 대기하는게 정상
echo 3 | concurrent -cmd="echo 1" -i
echo 3 | concurrent -cmd="echo {}" -i
echo 3 | concurrent -cmd="echo {}" 1 -i
seq 3 | concurrent -cmd="echo {}" 1 -i
seq 3 | concurrent -cmd="echo {}" -i

concurrent -cmd="echo 1" -count=2
concurrent -cmd="echo {}" -count=2
concurrent -cmd="echo {}" -count=2 1

fd . concurrent-test | concurrent -cmd="ls -l {}" -i
concurrent -cmd='ls -l {}' "concurrent-test/some space.txt"

rm -rf concurrent-test
*/
