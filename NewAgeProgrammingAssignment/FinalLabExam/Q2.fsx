
let applyTwice f x = f (f x)

let resultA = applyTwice (fun x -> x * 3) 5
printfn "(a) applyTwice (fun x -> x * 3) 5 = %d" resultA

let add x y = x + y
let addTen = add 10

let resultB = List.map addTen [1; 2; 3]
printfn "(b) List.map addTen [1; 2; 3] = %A" resultB

let resultC =
    [1 .. 6]
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)
    |> List.sum

printfn "(c) Sum of squares of odd numbers in [1 .. 6] = %d" resultC
