package main
import("testing";"math";"net/http/httptest")
func TestMonthly(t *testing.T){for _,x:=range []struct{p,r float64;n int;flat bool;want float64}{{120000,0,12,false,10000},{120000,.01,12,true,11200},{120000,.01,12,false,10661.85}}{if math.Abs(monthly(x.p,x.r,x.n,x.flat)-x.want)>1{t.Fatal(x)}}}
func TestMissingKey(t *testing.T){t.Setenv("API_NINJAS_KEY","");w:=httptest.NewRecorder();specs(w,httptest.NewRequest("GET","/api/specs?model=ronin",nil));if w.Code!=503{t.Fatal(w.Code)}}
