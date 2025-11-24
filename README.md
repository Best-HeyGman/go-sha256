# sha256

Just a super simple command line tool that calculates the sha256 sum of a file. Like this:
```sh
$ sha256 test.txt 
f2ca1bb6c7e907d06dafe4687e579fce76b37e4e93b7605022da52e6ccc26fd2
```

Super simple. I made it, because I knew that x86 processors have assembly instructions to speed up sha2 calculations and I wanted to see how the GNU sha256sum uses it. Turns out: It doesn't. Then I looked if the Go standard library uses them. They do. So I thought: Well, I'll just rewrite it in Go then and Go will use the optimized assembly and it will be faster. Well, isn't faster. Is pretty much the same speed. But hey, I kind of kept using it because I don't have to cut the filename from the output to get the raw sum as I have to with sha256sum, so that's a win.