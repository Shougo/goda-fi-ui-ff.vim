" For TestVimPreview: the preview window of a session quit from another tab
" page, and the buffers previewed. Failures go to $GODA_RESULT; it says "ok"
" without any.
set hidden noswapfile
let g:goda#auto_build = 0
let s:errors = []

function! s:check(name, got, want) abort
  if a:got !=# a:want
    call add(s:errors, printf('%s: got %s, want %s', a:name, string(a:got), string(a:want)))
  endif
endfunction

let s:params = #{split: 'horizontal', splitDirection: 'botright', winHeight: 5,
      \ winWidth: 20, autoResize: v:false, reversed: v:false,
      \ overwriteStatusline: v:false, startAutoAction: v:false, autoAction: {},
      \ previewSplit: 'horizontal', previewHeight: 3, previewWidth: 10,
      \ previewFloating: v:false, toggle: v:false, maxSize: 100000}

function! s:redraw(version) abort
  call goda_fi#ui#ff#_redraw('test', #{version: a:version, open: v:true,
        \ prevWinid: win_getid(), params: s:params, lines: ['x', 'y'],
        \ ids: [1, 2], input: '', cursor: 0, reset: v:true, done: v:true,
        \ highlights: [], info: [], status: ['', '']})
endfunction

function! s:preview(pv) abort
  call goda_fi#ui#ff#_preview('test', 1, a:pv, s:params)
  return getbufline('goda-fi-preview-test', 1, '$')
endfunction

function! s:run() abort
  call s:redraw(1)
  call s:check('contents', s:preview(#{kind: 'nofile', contents: ['p']}), ['p'])
  call s:check('windows', winnr('$'), 3)
  " Shown again in another tab page: the preview is there too.
  tabnew
  call s:redraw(2)
  call s:preview(#{kind: 'nofile', contents: ['q']})
  call s:check('windows of the tab pages', [tabpagewinnr(1, '$'), tabpagewinnr(2, '$')], [2, 3])
  " Quit from another one: its windows stay.
  tabnew
  new
  call goda_fi#ui#ff#_quit('test', 2)
  call s:check('windows after quit', [tabpagewinnr(2, '$'), tabpagewinnr(3, '$')], [2, 2])

  " A file whose name is a part of that of another buffer.
  let dir = $GODA_DIR . '/'
  execute 'edit' fnameescape(dir . 'ab')
  call setline(1, 'of ab')
  let bufnr = bufadd(dir . 'a')
  call bufload(bufnr)
  call setbufline(bufnr, 1, 'of a')
  call s:redraw(3)
  call s:check('path', s:preview(#{kind: 'buffer', path: dir . 'a'}), ['of a'])
  call s:check('expr', s:preview(#{kind: 'buffer', expr: dir . 'a'}), ['of a'])
endfunction

try
  for s:dir in split($GODA_RTP, "\n")
    execute 'set runtimepath^=' . fnameescape(s:dir)
  endfor
  call s:run()
catch
  call add(s:errors, v:throwpoint . ': ' . v:exception)
endtry
call writefile(empty(s:errors) ? ['ok'] : s:errors, $GODA_RESULT)
qall!
