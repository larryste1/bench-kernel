{ Pascal kernel - Conway B3/S23, flat array, ping-pong, neighbor table.
  Uses SysUtils for Now() timing. }

program ConwayKernel;

uses SysUtils;

type
  TByteArray = array of Byte;
  TInt32Array = array of Int32;

const
  Dirs: array[0..7, 0..1] of ShortInt = (
    (-1,-1), (-1,0), (-1,1),
    (0,-1),          (0,1),
    (1,-1),  (1,0),  (1,1)
  );

function CalcNeighbors(rows, cols: Integer): TInt32Array;
var
  total, r, c, k, base, nr, nc: Integer;
  arr: TInt32Array;
begin
  total := rows * cols;
  SetLength(arr, total * 8);
  for r := 0 to rows - 1 do
    for c := 0 to cols - 1 do
    begin
      base := (r * cols + c) * 8;
      for k := 0 to 7 do
      begin
        nr := (r + Dirs[k,0] + rows) mod rows;
        nc := (c + Dirs[k,1] + cols) mod cols;
        arr[base + k] := nr * cols + nc;
      end;
    end;
  CalcNeighbors := arr;
end;

procedure StepOne(var cur, next: TByteArray; var ni: TInt32Array; total: Integer);
var
  i, k, base, count: Integer;
begin
  for i := 0 to total - 1 do
  begin
    count := 0;
    base := i * 8;
    for k := 0 to 7 do
      Inc(count, cur[ni[base + k]]);
    if cur[i] = 1 then
    begin
      if (count = 2) or (count = 3) then next[i] := 1 else next[i] := 0;
    end
    else
    begin
      if count = 3 then next[i] := 1 else next[i] := 0;
    end;
  end;
end;

function AtoI(const s: string): Integer;
var
  i, v, sign: Integer;
begin
  v := 0; sign := 1; i := 1;
  if (Length(s) > 0) and (s[1] = '-') then begin sign := -1; i := 2; end;
  for i := i to Length(s) do
    if (s[i] >= '0') and (s[i] <= '9') then
      v := v * 10 + Ord(s[i]) - Ord('0')
    else break;
  AtoI := v * sign;
end;

var
  rows, cols, steps, total, i: Integer;
  seedFile, outFile: string;
  cur, next, tmp: TByteArray;
  ni: TInt32Array;
  f: File of Byte;
  txt: Text;
  t0, elapsed: Real;
  elapsedStr: string[20];
begin
  rows := AtoI(ParamStr(1));
  cols := AtoI(ParamStr(2));
  steps := AtoI(ParamStr(4));
  if (rows <= 0) or (cols <= 0) or (steps <= 0) then Halt(1);

  total := rows * cols;
  seedFile := ParamStr(3);
  outFile := ParamStr(5);

  Assign(f, seedFile); FileMode := 0; Reset(f, 1);
  SetLength(cur, total); SetLength(next, total);
  BlockRead(f, cur[0], total); Close(f);
  for i := 0 to total - 1 do next[i] := cur[i];

  ni := CalcNeighbors(rows, cols);

  t0 := Now;
  for i := 1 to steps do begin
    StepOne(cur, next, ni, total);
    tmp := cur; cur := next; next := tmp;
  end;
  elapsed := (Now - t0) * 86400000000.0;

  Str(Round(elapsed), elapsedStr);
  Assign(txt, outFile); Rewrite(txt);
  Write(txt, elapsedStr);
  Close(txt);
end.
