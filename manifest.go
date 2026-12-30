package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Every regular file from the selected archive is recorded, not just the DLL and EXE.
// Extra files that the program creates later are not considered archive files.
var reservedName = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|CONIN\$|CONOUT\$|COM[1-9¹²³]|LPT[1-9¹²³])$`)

func safeRel(n string) bool {
	if n == "" || strings.Contains(n, "\\") {
		return false
	}
	for _, p := range strings.Split(n, "/") {
		if p == "" || p == "." || p == ".." || strings.ContainsAny(p, `:<>"|?*`) || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || reservedName.MatchString(strings.TrimRight(strings.Split(p, ".")[0]," ")) {
			return false
		}
		for _, r := range p {
			if r < 32 {
				return false
			}
		}
	}
	return true
}
func sortedNames(m map[string]string) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
func checkManifest(root string, m map[string]string) error {
	if e:=ordinaryDirectory(root,false);e!=nil{return e}
	if len(m) == 0 {
		return fmt.Errorf("%s", diagnosticText("нет полной регистрации файлов"))
	}
	hasDLL, hasEXE := false, false
	seen := map[string]bool{}
	for _, n := range sortedNames(m) {
		expected := m[n]
		b, e := hex.DecodeString(expected)
		if !safeRel(n) || e != nil || len(b) != sha256.Size || seen[strings.ToLower(n)] {
			return fmt.Errorf(diagnosticText("некорректная запись: %s"), n)
		}
		seen[strings.ToLower(n)] = true
		if strings.EqualFold(n, "iMorph.dll") {
			hasDLL = true
		}
		if strings.EqualFold(n, "RuniMorph.exe") {
			hasEXE = true
		}
		// Reject symlinks for the file and each directory in its relative path.
		target := root
		for _, part := range strings.Split(n, "/") {
			target = filepath.Join(target, part)
			st, e := os.Lstat(target)
			if e != nil {
				return fmt.Errorf(diagnosticText("не найден или недоступен %s"), n)
			}
			if st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf(diagnosticText("ссылка вместо файла: %s"), n)
			}
		}
		st, e := os.Stat(target)
		if e != nil || !st.Mode().IsRegular() {
			return fmt.Errorf(diagnosticText("недопустимый файл %s"), n)
		}
		f, e := os.Open(target)
		if e != nil {
			return fmt.Errorf(diagnosticText("ошибка чтения %s"), n)
		}
		h := sha256.New()
		_, e = io.Copy(h, f)
		f.Close()
		if e != nil {
			return fmt.Errorf(diagnosticText("ошибка чтения %s"), n)
		}
		if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expected) {
			return fmt.Errorf(diagnosticText("изменён %s"), n)
		}
	}
	if !hasDLL || !hasEXE {
		return fmt.Errorf("%s", diagnosticText("в регистрации нет основных файлов"))
	}
	return nil
}
func copyManifest(src, dst string, m map[string]string) error {
	if e:=ordinaryDirectory(dst,true);e!=nil{return e}
	if e := checkManifest(src, m); e != nil {
		return e
	}
	for _, n := range sortedNames(m) {
		target := filepath.Join(dst, filepath.FromSlash(n))
		if e := os.MkdirAll(filepath.Dir(target), 0755); e != nil {
			return e
		}
		r, e := os.Open(filepath.Join(src, filepath.FromSlash(n)))
		if e != nil {
			return e
		}
		w, e := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			r.Close()
			return e
		}
		_, e = io.Copy(w, r)
		ce := w.Close()
		r.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return checkManifest(dst, m)
}

// Only remove a newly parked tree whose entire contents exactly match a
// registered package. Extra files/directories, changed hashes and links
// preserve the complete tree. Never recursively delete an unknown tree.
func exactManagedTree(root string,files map[string]string)bool{
	if ordinaryDirectory(root,false)!=nil||len(files)==0{return false}
	dirs:=map[string]bool{".":true}
	for n,sum:=range files{
		b,e:=hex.DecodeString(sum);if !safeRel(n)||e!=nil||len(b)!=sha256.Size{return false}
		for d:=filepath.Dir(filepath.FromSlash(n));d!=".";d=filepath.Dir(d){dirs[filepath.ToSlash(d)]=true}
	}
	st,e:=os.Lstat(root);if e!=nil||!st.IsDir()||st.Mode()&os.ModeSymlink!=0{return false}
	count:=0
	e=filepath.WalkDir(root,func(path string,d os.DirEntry,e error)error{
		if e!=nil{return e}
		rel,e:=filepath.Rel(root,path);if e!=nil{return e};rel=filepath.ToSlash(rel)
		info,e:=d.Info();if e!=nil{return e}
		if info.Mode()&os.ModeSymlink!=0{return fmt.Errorf("link")}
		if info.IsDir(){if !dirs[rel]{return fmt.Errorf("extra directory")};return nil}
		sum,ok:=files[rel];if !ok||!info.Mode().IsRegular(){return fmt.Errorf("extra file")}
		r,e:=os.Open(path);if e!=nil{return e}
		h:=sha256.New();_,e=io.Copy(h,r);ce:=r.Close();if e==nil{e=ce}
		if e!=nil||!strings.EqualFold(hex.EncodeToString(h.Sum(nil)),sum){return fmt.Errorf("changed file")}
		count++;return nil
	})
	return e==nil&&count==len(files)
}
func discardManagedTree(root string,files map[string]string)bool{
	root=filepath.Clean(root)
	if !exactManagedTree(root,files){return false}
	dirs:=map[string]bool{}
	for _,n:=range sortedNames(files){
		p:=filepath.Join(root,filepath.FromSlash(n))
		if e:=os.Remove(p);e!=nil{return false}
		for d:=filepath.Dir(p);d!=root;d=filepath.Dir(d){dirs[d]=true}
	}
	order:=make([]string,0,len(dirs));for d:=range dirs{order=append(order,d)}
	sort.Slice(order,func(i,j int)bool{return len(order[i])>len(order[j])})
	for _,d:=range order{if e:=os.Remove(d);e!=nil{return false}}
	return os.Remove(root)==nil
}

// Inspect every entry, including ones outside the chosen package prefix.
// This bounds work after the ZIP reader has parsed the central directory.
const maxArchiveEntries=4096
func validateArchiveHeaders(files []*zip.File)error{
	if len(files)==0||len(files)>maxArchiveEntries{return fmt.Errorf("%s", diagnosticText("недопустимое количество файлов в ZIP"))}
	seen:=map[string]bool{}
	for _,f:=range files{
		n:=strings.TrimSuffix(strings.ReplaceAll(f.Name,"\\","/"),"/")
		key:=strings.ToLower(n)
		if !safeRel(n)||seen[key]{return fmt.Errorf(diagnosticText("недопустимый или повторяющийся путь в ZIP: %s"),n)}
		seen[key]=true
		if !f.FileInfo().IsDir()&&!f.Mode().IsRegular(){return fmt.Errorf(diagnosticText("неподдерживаемый тип файла в ZIP: %s"),n)}
	}
	return nil
}
